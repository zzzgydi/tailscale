// Copyright (c) Tailscale Inc & contributors
// SPDX-License-Identifier: BSD-3-Clause

//go:build !ts_omit_serve && !go1.24

package ipnlocal

import "github.com/metacubex/http"

// Filesystem serving requires os.Root to confine symlinks to the served tree.
func (b *LocalBackend) serveFileOrDirectory(w http.ResponseWriter, r *http.Request, fileOrDir, mountPoint string) {
	http.Error(w, "file serving requires Go 1.24 or later", http.StatusNotImplemented)
}
