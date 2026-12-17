# deskwatch

A real-time webcam detector for people, hands and motion, written in pure Go
with no third-party dependencies. It is meant as a study-focus tool and as a way
to learn how these detectors work inside.

Motion detection comes first; small CNNs written from scratch follow. See the
roadmap in [CLAUDE.md](CLAUDE.md).

## Setup

You need Go 1.27 or newer and, for webcam access, ffmpeg:

```sh
brew install ffmpeg
```

List the available cameras:

```sh
ffmpeg -f avfoundation -list_devices true -i ""
```

On first use macOS asks for camera access for your terminal app. You can change
this later under System Settings > Privacy & Security > Camera.
