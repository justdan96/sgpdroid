# SGPdroid

Fyne-based SuperGenPass password generator for desktop and Android.

*Disclaimer: the majority of the code in this repository has been AI-generated, I cannot vouch for the quality or correctness. Use at your own risk.*

## Setup

1. Install Go 1.23+ and Fyne dependencies.

## Run

```bash
go mod tidy
go run .
```

## Build

This repository is compatible with `fyne-cross` for Android builds.

Example:

```bash
fyne-cross android -app-id io.github.justdan96.sgpdroid -icon sgpdroid.png -app-version 0.0.2 -app-build 1
```

Alternatively to run a native build:

```bash
fyne package -os android -appID io.github.justdan96.sgpdroid -icon sgpdroid.png -appVersion 0.0.2 -appBuild 1
```
