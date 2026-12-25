package atomicwrite

import (
	"io/fs"
)

// writeIfChanged carries the WriteIfChanged decision tree shared by
// WriteIfChanged and WriteIfChangedWithPerm. A nil perm stages with the
// existing file's mode (or the 0o644 default for new files); a non-nil perm
// pins the mode the file is created and written with.
func writeIfChanged(path string, data []byte, perm *fs.FileMode) (bool, error) {
	existing, fingerprintErr := FingerprintFile(path)
	if fingerprintErr != nil {
		return false, fingerprintErr
	}

	// First write: file does not exist yet — no content to compare or protect.
	if existing.IsZero() {
		firstWriteErr := writeFirst(path, data, perm)

		return true, firstWriteErr
	}

	// Content unchanged — skip the write entirely. The file is left
	// untouched: no chmod, no mtime bump, no file-watcher trigger.
	if FingerprintFromBytes(data) == existing {
		return false, nil
	}

	// Content differs — verified write catches concurrent modification.
	if writeErr := writeChanged(path, data, existing, perm); writeErr != nil {
		return false, writeErr
	}

	return true, nil
}

// writeFirst performs the first-write branch: a plain atomic write, since
// there is no prior content to protect. A pinned perm decides the new
// file's mode; otherwise the 0o644 default applies.
func writeFirst(path string, data []byte, perm *fs.FileMode) error {
	if perm != nil {
		return WriteWithPerm(path, data, *perm)
	}

	return Write(path, data)
}

// writeChanged performs the changed-content branch: a TOCTOU-verified write
// against the fingerprint read at the top of the decision tree. A pinned
// perm decides the staged file's mode; otherwise the existing file's mode
// is preserved.
func writeChanged(path string, data []byte, fingerprint Fingerprint, perm *fs.FileMode) error {
	if perm != nil {
		return writeVerifiedWithPerm(path, data, *perm, fingerprint)
	}

	return WriteVerified(path, data, fingerprint)
}

// writeVerifiedWithPerm is WriteVerified with a pinned staging permission:
// the temp file is created with perm instead of the target's existing mode,
// so the file appears atomically with the requested mode after the
// fingerprint verification passes.
func writeVerifiedWithPerm(path string, data []byte, perm fs.FileMode, fingerprint Fingerprint) error {
	tmpPath, err := tempPathFor(path)
	if err != nil {
		return err
	}

	stageErr := writeAndSync(tmpPath, data, perm)
	if stageErr != nil {
		return stageErr
	}

	return commitVerified(path, tmpPath, fingerprint)
}
