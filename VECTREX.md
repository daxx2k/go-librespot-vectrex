# Vectrex ARMv6 diagnostics

This experimental branch starts at go-librespot v0.10.8. It targets the original Raspberry Pi Zero W. It uses the existing Spotify Connect session, codec selection and PCM pipe. It does not supply missing keys or change licensing.

## Running

Set `VX_KEY_DIAG=1` on the daemon process to log one summary per audio key request and return a key refusal as a load error instead of automatically advancing the queue. Leave it unset for the upstream skip policy. The summary contains only the outcome, number of attempts and elapsed milliseconds. Other upstream logs can include private data. Share only the filtered summary.

```sh
journalctl -u go-librespot -o cat | grep -oE 'vx-key result=[a-z0-9_]+ attempts=[0-9]+ elapsed_ms=[0-9]+'
```

A result of `refused_1` means the access point returned error code 1. It does not identify the account policy behind that decision. A local HTTP 200 on a play command only acknowledges the command. Check playback separately.

The decoder rejects truncated refusal codes. Responses with no complete sequence number are ignored so they cannot be mistaken for request zero.

## Building and testing

For a Linux x86-64 build host with Docker, the upstream build route is `./crosscompile.sh armv6_rpi`. See [CROSS_COMPILE.md](CROSS_COMPILE.md).

The test build used Go 1.25.14, CGO, Clang, Linux ARM hard float, a Raspberry Pi OS 13 armhf sysroot and the Pi's shared libraries. For a native build on that OS with Go 1.25, GCC, pkg-config and development packages for ALSA, FLAC, mpg123, Ogg and Vorbis installed, use the following commands. Allow sufficient disk space for the Go cache.

```sh
export GOOS=linux GOARCH=arm GOARM=6 CGO_ENABLED=1
export CGO_CFLAGS='-O2 -march=armv6 -mfpu=vfp -mfloat-abi=hard -marm -D_FILE_OFFSET_BITS=64 -D_TIME_BITS=64'
go test -p 1 -tags 'netgo test_unit' ./audio ./daemon
go build -p 1 -trimpath -tags netgo -ldflags '-s -w' -o vectrex-armv6 ./cmd/daemon
```

Do not run two daemons against the same configuration directory or audio pipe. The live test used a temporary copy of the configuration and a separate muted pipe. Two independent track loads each received one refusal and no automatic skips. Audio playback remains unresolved.

## Session checks

With `VX_KEY_DIAG=1`, the `vx-session` summaries report whether the access point and Login5 agree on a nonempty account name, a client token is present, the product type is known and Premium, and Connect has completed initial state setup. Only boolean values are emitted in these summaries. Presence does not establish that a token authorizes a specific track.

To isolate startup timing, wait for both the product and ready summaries before issuing one play command. A code 1 refusal after readiness does not establish the server's reason. This branch does not change login behavior, and removes an upstream debug log of the client token.
