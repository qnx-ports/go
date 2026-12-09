#!/bin/bash

# Build helper for cross-building the QNX port from a Linux host with a
# QNX SDP 8.0 installed (source its qnxsdp-env.sh first).
# NOTE: amd64-only at the moment: everything below hardcodes GOARCH=amd64
# and the ntox86_64 toolchain names. The arm64 flow is the same with
# ntoaarch64-* / GOARCH=arm64 (self-hosted on-device builds are covered
# by the device docs instead).

set -e

MYPATH="$(cd -- "$(dirname "$0")" && pwd)"
ROOTPATH="$(realpath "$MYPATH/../..")"

build_target_go() {
    # export GO_DISTFLAGS=-d

    echo "Building Go for target QNX amd64"
    echo "--------------------"

    if test -z "$QNX_HOST"; then
        echo "Missing QNX SDP.  Did you forget to source your SDP env?"
        return 1
    fi

    ( cd "$ROOTPATH/src"
      export CGO_ENABLED=1
      export GOOS=qnx
      export GOARCH=amd64
      export CC_FOR_TARGET=ntox86_64-gcc
      export CXX_FOR_TARGET=ntox86_64-g++
      export PATH=$ROOTPATH/bin:$PATH
      ./all.bash )
}

build_host_go() {
    echo "Building Go for host $(uname)"
    echo "--------------------"
    ( cd "$ROOTPATH/src"
      ./all.bash )
}

is_build_required() {
    # If there are no arguments at all, we are up-to-date
    if test "$#" -lt 1; then
        return 1;
    fi

    # If there are no source files, we are always up-to-date
    if test "$1" == '--'; then
        return 1
    fi

    local NEWEST_SRC="$1"
    shift
    while test "$1" != '--'; do
        if test "$#" -eq 0; then
            # All we had was sources, force a build.
            return 0;
        fi

        if test $NEWEST_SRC -ot "$1"; then
            NEWEST_SRC="$1"
        fi
        shift
    done

    shift
    local OLDEST_TGT="$1"
    while test "$#" -gt 0; do
        if test $OLDEST_TGT -nt "$1"; then
            OLDEST_TGT="$1"
        fi
        shift
    done

    if test "$NEWEST_SRC" -nt "$OLDEST_TGT"; then
        return 0
    else
        return 1
    fi
}

generate_syscall() {
    local GENPATH="src/syscall"
    local SRCS=($(ls -d "$ROOTPATH/$GENPATH/"[^z]*qnx* 2>/dev/null))
    local TGTS=($(ls -d "$ROOTPATH/$GENPATH/"z*qnx* 2>/dev/null))

    if test -z "$QNX_HOST"; then
        echo "Missing QNX SDP.  Did you forget to source your SDP env?"
        return 1
    fi

    if is_build_required "${SRCS[@]}" -- "${TGTS[@]}"; then
        echo "Generating files in ${GENPATH}..."

        ( cd "$ROOTPATH/$GENPATH"
          export GOOS=qnx
          export GOARCH=amd64
          # export PATH=$ROOTPATH/bin:$PATH
          ./mkall.sh )
    else
        echo "Not rebuilding syscall files in $GENPATH"
    fi
}

generate_unix() {
    local GENPATH="src/cmd/vendor/golang.org/x/sys/unix"
    local SRCS=($(ls -d "$ROOTPATH/src/syscall/"z*qnx* 2>/dev/null))
    local TGTS=($(ls -d "$ROOTPATH/$GENPATH/"z*qnx* 2>/dev/null))

    if is_build_required "$ROOTPATH/$GENPATH/mkerrors.sh" -- "$ROOTPATH/$GENPATH/zerrors_qnx_amd64.go"; then
        rm "$ROOTPATH/$GENPATH/zerrors_qnx_amd64.go"
    fi

    if test ! -f "$ROOTPATH/$GENPATH/zerrors_qnx_amd64.go"; then
        echo "Generating zerrors_qnx_amd64.go"
        ( export GOOS=qnx
          export GOARCH=amd64
          "$ROOTPATH/$GENPATH/mkerrors.sh" > "$ROOTPATH/$GENPATH/zerrors_qnx_amd64.go" )
    fi

    if is_build_required "${SRCS[@]}" -- "${TGTS[@]}"; then
        echo "Generating files in ${GENPATH}..."
        for file in ztypes_qnx_amd64.go; do
            cp "$ROOTPATH/src/syscall/$file" "$ROOTPATH/$GENPATH/$file"

            # Update the package
            sed 's/^package syscall$/package unix/g' -i "$ROOTPATH/$GENPATH/$file"
        done
    else
        echo "Not rebuilding files in $GENPATH"
    fi

    if is_build_required "$ROOTPATH/$GENPATH/syscall_qnx.go" -- "$ROOTPATH/$GENPATH/zsyscall_qnx_amd64.go"; then
        echo "Generating zsyscall_qnx_amd64.go"
        "$ROOTPATH/src/syscall/mksyscall.pl" -tags qnx "$ROOTPATH/$GENPATH/syscall_qnx.go" > "$ROOTPATH/$GENPATH/zsyscall_qnx_amd64.go"

        sed -e 's/^package syscall/package unix/g' \
            -e '/^import "unsafe"/a import "syscall"' \
            -i "$ROOTPATH/$GENPATH/zsyscall_qnx_amd64.go"
    else
        echo "Not generating zsyscall_qnx_amd64.go"
    fi
}


build() {
    if test -z $(which gawk); then
        # gawk is required for the extra parameter to the match()
        # command, which allows us to put the matches into an array
        # and extract them.  It's used in mkerrors.sh.
        echo "Missing gawk.  Cannot build." >&2
        return 1
    fi

    if test ! -x "$ROOTPATH/bin/go"; then
        build_host_go
    fi

    generate_syscall
    generate_unix

    build_target_go
}

build
