# Architecture

The composition root registers adapters. The CLI parses arguments, core selects a registry adapter and obtains a snapshot, the adapter returns formatted source, and core invokes the filesystem layer unless dry-run is requested. Adapters do not depend on CLI or write files. Registry selection is independent of CLI; duplicate IDs and extensions are rejected. Language-specific settings travel through an options map and are validated by the adapter.

The Go adapter parses existing source, preserves declarations and comments, and formats the result before it can be persisted. Duplicate detection across files is conservative around build constraints. Filesystem operations use same-directory temporary files and check for changes, but are not a transactional lock. See README limitations.
