# Vendored jiti

This directory is a byte-for-byte copy of the jiti runtime vendored by microPi for loading TypeScript extensions:

- source: `/home/dusti/repos/microPi/coding/extension/host/subprocess/runtime-node/shims/jiti/`
- package: `jiti` version `2.7.0` (see `package.json`)
- license: MIT (see `LICENSE`)

It is kept verbatim so the benchmark's TypeScript transform is identical to microPi's extension loader. The only added file is this provenance note.
