// Package examples holds rollproof's examples for systems that consume
// messages: the shared core of a custom probe, one sample system that plays a
// team's consumer, and one folder for each example. A team copies the core's
// folder and an example's folder into its own repository; it never imports the
// core, so the core's path is not one that go get can fetch.
package examples
