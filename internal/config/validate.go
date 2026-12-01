package config

import (
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode"

	"github.com/google/go-containerregistry/pkg/name"
	"github.com/google/go-containerregistry/pkg/v1/tarball"
	"k8s.io/apimachinery/pkg/labels"
)

// absolutePaths makes every path of the file absolute from the file's folder, and finds out
// which charts are paths. Commands start in Dir, so their arguments stay as written.
func absolutePaths(c *Config) {
	abs := func(p string) string {
		if p == "" || filepath.IsAbs(p) {
			return p
		}
		return filepath.Join(c.Dir, p)
	}
	for i := range c.Registries {
		c.Registries[i].CA = abs(c.Registries[i].CA)
	}
	for name, im := range c.Images {
		im.Archive = abs(im.Archive)
		c.Images[name] = im
	}
	if c.Deploy.Helm == nil {
		return
	}
	for _, r := range []*Release{c.Deploy.Helm.Previous, c.Deploy.Helm.Candidate} {
		if r == nil {
			continue
		}
		if r.Chart != "" && !strings.HasPrefix(r.Chart, "oci://") {
			if p := filepath.Clean(abs(r.Chart)); exists(p) {
				r.Chart, r.IsPath = p, true
			}
		}
		for i := range r.Values {
			r.Values[i].File = abs(r.Values[i].File)
		}
	}
}

func exists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

var (
	imageNameRe   = regexp.MustCompile(`^[a-z0-9]+(?:(?:[._]|__|-+)[a-z0-9]+)*$`)
	headerTokenRe = regexp.MustCompile("^[A-Za-z0-9!#$%&'*+.^_`|~-]+$")
	imageRefRe    = regexp.MustCompile(`^\$\{images\.[^}]+\.ref\}$`)
	// imageDigestRe is a reference that ends in @${images.NAME.digest}, whose part before the @ is
	// a literal repository, with no $ and no @ of its own, or exactly ${images.NAME.repository}.
	imageDigestRe = regexp.MustCompile(`^(?:[^$@]+|\$\{images\.[^}]+\.repository\})@\$\{images\.[^}]+\.digest\}$`)
)

// placeholderDigest and placeholderRepository stand in for the ${images.…} forms of
// probe.custom.image when it is checked, before the images exist (section 8).
const (
	placeholderDigest     = "sha256:0000000000000000000000000000000000000000000000000000000000000000"
	placeholderRepository = "rollproof.test/placeholder"
)

// imageFormAnyRe is any one ${images.NAME.digest}, .repository or .ref form.
var imageFormAnyRe = regexp.MustCompile(`\$\{images\.[^}]+\.(digest|repository|ref)\}`)

// imageHasDigest reports whether probe.custom.image, as Load reads it before the images are
// stored, names a digest: a reference with @ and a digest, the form ${images.NAME.ref} alone, or
// a reference that ends in @${images.NAME.digest}. Before that @ stands a literal repository or
// ${images.NAME.repository}; a part that holds an @ of its own is refused. Each form is then
// replaced by a placeholder, a reference with a digest for .ref, a digest for .digest and a
// repository for .repository, and the result must parse as a reference with a digest, so that a
// literal part that no runtime could pull, such as one with a space, is refused at load.
func imageHasDigest(image string) bool {
	if strings.Contains(image, "${") && !imageRefRe.MatchString(image) && !imageDigestRe.MatchString(image) {
		return false
	}
	filled := imageFormAnyRe.ReplaceAllStringFunc(image, func(form string) string {
		switch imageFormAnyRe.FindStringSubmatch(form)[1] {
		case "digest":
			return placeholderDigest
		case "repository":
			return placeholderRepository
		}
		return placeholderRepository + "@" + placeholderDigest
	})
	_, err := name.NewDigest(filled)
	return err == nil
}

var reservedNamespaces = map[string]bool{
	"kube-system": true, "kube-public": true, "kube-node-lease": true,
	"local-path-storage": true, "rollproof-probe": true,
}

// validate returns the first rejection of sections 7 and 8. An image archive is read when the
// file is loaded, so that both of its rejections come before a cluster exists.
func validate(c *Config, x *index) error {
	d := c.Deploy
	if (d.Helm != nil) == (d.Commands != nil) {
		return x.reject("deploy", "exactly one of deploy.helm and deploy.commands")
	}
	if (c.Probe.HTTP != nil) == (c.Probe.Custom != nil) {
		return x.reject("probe", "exactly one of probe.http and probe.custom")
	}

	if err := validateImages(c.Images, x); err != nil {
		return err
	}

	if h := d.Helm; h != nil {
		if err := validateHelm(h, x); err != nil {
			return err
		}
	}
	for i, cmd := range c.Setup {
		if err := checkCommand(fmt.Sprintf("setup[%d]", i), cmd, true, x); err != nil {
			return err
		}
	}
	if k := d.Commands; k != nil {
		if err := validateCommands(k, x); err != nil {
			return err
		}
	}

	if d.Namespace == "" {
		return x.reject("deploy.namespace", "required")
	}
	if reservedNamespaces[d.Namespace] {
		return x.reject("deploy.namespace", "reserved for the cluster or the probe")
	}
	if _, err := labels.Parse(d.Selector); err != nil {
		return x.reject("deploy.selector", "not a valid label selector")
	}

	if c.Limits.Silence >= c.Limits.Steady {
		return x.reject("limits.silence", "must be shorter than limits.steady")
	}
	if c.Limits.Silence >= c.Limits.Settle {
		return x.reject("limits.silence", "must be shorter than limits.settle")
	}

	if h := c.Probe.HTTP; h != nil {
		if err := validateHTTP(h, c.Limits.Silence, x); err != nil {
			return err
		}
	}
	if cu := c.Probe.Custom; cu != nil {
		if err := validateCustom(cu, x); err != nil {
			return err
		}
	}

	return validateRegistries(c, x)
}

// validateImages returns the first rejection of the images, taken in the
// order of their names: the name, then exactly one of local and archive, then
// as, then the archive itself.
func validateImages(images map[string]Image, x *index) error {
	names := make([]string, 0, len(images))
	for name := range images {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		path := "images." + name
		im := images[name]
		if !imageNameRe.MatchString(name) {
			return x.reject(path, "the name must be lower-case letters and digits, joined by a dot, one or two underscores, or dashes")
		}
		if (im.Local != "") == (im.Archive != "") {
			return x.reject(path, "exactly one of local and archive")
		}
		if im.As != "" {
			if problem := asProblem(im.As); problem != "" {
				return x.reject(path+".as", problem)
			}
		}
		if im.Archive != "" {
			if problem := checkArchive(im.Archive); problem != "" {
				return x.reject(path+".archive", problem)
			}
		}
	}
	return nil
}

// validateHelm returns the first rejection of deploy.helm: its release, its
// candidate, then the previous release and the candidate.
func validateHelm(h *Helm, x *index) error {
	if h.Release == "" {
		return x.reject("deploy.helm.release", "required")
	}
	if h.Candidate == nil {
		return x.reject("deploy.helm.candidate", "required")
	}
	for _, role := range []struct {
		name string
		r    *Release
	}{{"previous", h.Previous}, {"candidate", h.Candidate}} {
		if role.r == nil {
			continue
		}
		if err := validateRelease("deploy.helm."+role.name, role.r, x); err != nil {
			return err
		}
	}
	return nil
}

// validateCommands returns the first rejection of deploy.commands: install is
// required, each of the three lists that is present must hold a program that
// is not empty, and rollback needs deploy.
func validateCommands(k *Commands, x *index) error {
	if len(k.Install) == 0 {
		return x.reject("deploy.commands.install", "required")
	}
	for _, l := range []struct {
		name string
		cmd  []string
	}{{"install", k.Install}, {"deploy", k.Deploy}, {"rollback", k.Rollback}} {
		if err := checkCommand("deploy.commands."+l.name, l.cmd, l.cmd != nil, x); err != nil {
			return err
		}
	}
	if len(k.Rollback) > 0 && len(k.Deploy) == 0 {
		return x.reject("deploy.commands.deploy", "required beside deploy.commands.rollback")
	}
	return nil
}

// validateCustom returns the first rejection of probe.custom: its image is
// required, the program of its command, when it has one, must not be empty,
// and its image must name a digest.
func validateCustom(cu *Custom, x *index) error {
	if cu.Image == "" {
		return x.reject("probe.custom.image", "required")
	}
	if err := checkCommand("probe.custom.command", cu.Command, false, x); err != nil {
		return err
	}
	if !imageHasDigest(cu.Image) {
		return x.reject("probe.custom.image", "must name a digest: REPOSITORY@sha256:…, ${images.NAME.ref}, or a reference that ends in @${images.NAME.digest}")
	}
	return nil
}

// checkArchive returns the problem with the image archive at path, an absolute path, as a phrase
// that quotes no value; it is empty when the file is a tar that holds a manifest.json naming
// exactly one image the tool can read. A missing file gives "does not exist"; more than one image
// "holds more than one image"; anything else "is not an image archive the tool can read". A path
// that is not a regular file, such as a folder, a FIFO or a terminal, is never opened, so that it
// cannot block the load.
func checkArchive(path string) (problem string) {
	const notAnArchive = "is not an image archive the tool can read"
	fi, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return "does not exist"
		}
		return notAnArchive
	}
	if !fi.Mode().IsRegular() {
		return notAnArchive
	}
	m, err := tarball.LoadManifest(func() (io.ReadCloser, error) { return os.Open(path) })
	if err != nil || len(m) == 0 {
		return notAnArchive
	}
	if len(m) > 1 {
		return "holds more than one image"
	}
	if _, err := tarball.ImageFromPath(path, nil); err != nil {
		return notAnArchive
	}
	return ""
}

func validateRelease(path string, r *Release, x *index) error {
	if r.Chart == "" {
		return x.reject(path+".chart", "required")
	}
	if strings.IndexFunc(r.Chart, unicode.IsControl) >= 0 {
		return x.reject(path+".chart", "must not hold a control character")
	}
	if chartHoldsUserInfo(r.Chart) {
		return x.reject(path+".chart", "must not hold a user name or password")
	}
	if chartHoldsQuery(r.Chart) {
		return x.reject(path+".chart", "must not hold a query")
	}
	switch {
	case r.IsPath && r.Version != "":
		return x.reject(path+".version", "not allowed beside a chart that is a path")
	case !r.IsPath && r.Version == "":
		return x.reject(path+".version", "required for a chart that is not a path")
	}
	for i, v := range r.Values {
		vp := fmt.Sprintf("%s.values[%d]", path, i)
		if v.File == "" && len(v.Inline) == 0 {
			return x.reject(vp, "must not be empty")
		}
		if strings.Contains(v.File, ",") {
			return x.reject(vp, "Helm splits a values file's path at a comma")
		}
	}
	return nil
}

// chartHoldsUserInfo says whether a chart reference in URL form has a user part. A form that
// does not parse is judged by an at sign before the first slash after "://".
func chartHoldsUserInfo(chart string) bool {
	_, rest, ok := strings.Cut(chart, "://")
	if !ok {
		return false
	}
	if u, err := url.Parse(chart); err == nil {
		return u.User != nil
	}
	authority, _, _ := strings.Cut(rest, "/")
	return strings.Contains(authority, "@")
}

// chartHoldsQuery says whether a chart reference in URL form has a query, which may carry a
// credential. A form that does not parse is judged by a question mark before any number sign.
func chartHoldsQuery(chart string) bool {
	_, rest, ok := strings.Cut(chart, "://")
	if !ok {
		return false
	}
	if u, err := url.Parse(chart); err == nil {
		return u.RawQuery != ""
	}
	beforeFragment, _, _ := strings.Cut(rest, "#")
	return strings.Contains(beforeFragment, "?")
}

func validateHTTP(h *HTTP, silence time.Duration, x *index) error {
	if h.URL == "" {
		return x.reject("probe.http.url", "required")
	}
	u, err := url.Parse(h.URL)
	if err != nil {
		return x.reject("probe.http.url", "not a URL")
	}
	switch {
	case u.User != nil:
		return x.reject("probe.http.url", "must not carry a user name or a password")
	case u.Scheme != "http" && u.Scheme != "https":
		return x.reject("probe.http.url", "the scheme must be http or https")
	case u.Hostname() == "":
		return x.reject("probe.http.url", "names no host")
	}

	// The probe gets a header as --header NAME=VALUE and splits it at the first "=", so a name
	// that is not a token, or a value with a line break, would send another header than the
	// one written.
	headerNames := make([]string, 0, len(h.Headers))
	for name := range h.Headers {
		headerNames = append(headerNames, name)
	}
	sort.Strings(headerNames)
	for _, name := range headerNames {
		if !headerTokenRe.MatchString(name) {
			return x.reject("probe.http.headers", "a header name must be a token")
		}
		if strings.ContainsAny(h.Headers[name], "\r\n\x00") {
			return x.reject("probe.http.headers."+name, "must not hold a line break or NUL")
		}
	}

	if h.Timeout+time.Second >= silence {
		return x.reject("probe.http.timeout", "plus one second must be shorter than limits.silence")
	}
	return nil
}

// checkCommand rejects a command list that is present with no items (when present is true) and
// one whose program, the first item, is the empty string. An empty argument after the program is
// a real argument.
func checkCommand(path string, cmd []string, present bool, x *index) error {
	if len(cmd) == 0 {
		if present {
			return x.reject(path, "must not be empty")
		}
		return nil
	}
	if cmd[0] == "" {
		return x.reject(path+"[0]", "must not be empty")
	}
	return nil
}
