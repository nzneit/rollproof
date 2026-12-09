// The shared core of a probe for a system that consumes messages. One
// instance is one probe process: it sends numbered test messages at a steady
// rate and judges each by the trace. It hides the contract's rules on lines,
// time, silence and stopping. Limit: a deadline of 8 s at most.
package msgprobe
