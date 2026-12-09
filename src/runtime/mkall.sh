#!/bin/bash

# Regenerates the QNX runtime definitions (self-hosted on QNX, or
# cross from a Linux host with the QNX SDP on PATH).
#
# Two-stage generation, same pattern as netbsd: defs_qnx.go is the
# architecture-independent cgo INPUT and defs_qnx_<goarch>.go the
# arch-specific cgo INPUT (both //go:build ignore). NEVER write godefs
# output over those files. The generated output is
# defs1_qnx_<goarch>.go: the concatenation of the godefs runs over the
# common input and the arch-specific input, with the second run's
# 5-line header dropped (documented in defs_qnx.go as well).
#
# NOT regenerated here: sys2_qnx_<goarch>.{s,go}. They were originally
# produced by a pull script that lifted libc trampolines out of the
# OpenBSD/Darwin runtime files (checked-in headers say so: "from
# sys_openbsd2.go", "from sys_openbsd_amd64.s"), but upstream has since
# deleted sys_openbsd2.go, the awk in that script fatals on current
# gawk (whole-array `delete LINES`), and the checked-in files carry
# hand edits (e.g. the qnx-specific mstart_stub comment). Until triage
# task B26 re-derives the generator, treat them as hand-maintained.

function build() {
    if [ -z "$CC" ]; then
        # Default to the SDP cross compilers on a Linux host; on a native
        # QNX host pass CC=cc (see arch restriction note below).
        case "$GOARCH" in
            amd64) export CC=ntox86_64-gcc ;;
            arm64) export CC=ntoaarch64-gcc ;;
        esac
    fi
    go tool cgo -godefs defs_qnx.go >/tmp/defs1.tmp.$$
    go tool cgo -godefs defs_qnx_${GOARCH}.go | tail -n +6 >>/tmp/defs1.tmp.$$
    gofmt -w /tmp/defs1.tmp.$$
    mv /tmp/defs1.tmp.$$ defs1_qnx_${GOARCH}.go
}

# Regenerate both architectures by default; pass one or more GOARCHes on
# the command line to restrict the run (required with CC=cc, since the
# native compiler only matches its own architecture).
if [ $# -gt 0 ]; then
    ARCHES="$@"
else
    ARCHES="amd64 arm64"
fi
for GOARCH in $ARCHES; do
    GOOS=qnx build
done
