// Package examples holds rollproof's examples for systems that consume
// messages: the shared core of a custom probe, one sample system that plays a
// team's consumer, and one folder for each example. A team copies the core's
// folder and an example's folder into its own repository. The core is under
// internal/, so no code outside this module can import it, and the copy is the
// team's.
package examples
