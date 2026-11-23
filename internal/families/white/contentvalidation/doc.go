// Package contentvalidation holds the format-neutral comparison rules used by
// the FF13 import validators.
//
// The package deliberately imports only the standard library. It receives
// content that has already been read/decoded by the per-codec adapters in
// service and only compares it. It never decompresses, compresses or touches
// the filesystem.
package contentvalidation
