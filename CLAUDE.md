# deskwatch

Real-time webcam detector for people, hands and motion. A study-focus tool and a
learning project: the owner wants to understand every line.

## Hard constraints

- Go standard library only. No GoCV, ONNX runtime or gonum.
- The CNN (conv, ReLU, pooling, dense, softmax, backprop, SGD) is written from
  scratch here. Training happens in Go.
- Small inputs (e.g. 64x64 grayscale) so it runs fast on CPU. Use goroutines
  only where they actually help.
- macOS is the target. `ffmpeg` is the only allowed external tool, used to pipe
  webcam frames. The frame source stays behind an interface so a Linux V4L2
  source can be added later.

## How to work

- Go step by step. Propose a plan and wait for an OK before writing code.
- Explain the "why" briefly for each new concept.
- Write tests for the math parts (gradient checks for layers, etc.).
- Small commits, one feature per commit.
- Idiomatic Go: clear package boundaries, small interfaces, errors returned,
  not panicked.
- Keep this file and its roadmap up to date.

## Roadmap

- [x] Project setup
- [x] Frame source (ffmpeg pipe)
- [x] Motion detection (frame differencing)
- [x] Data collection tool
- [x] Import COCO person photos
- [x] CNN layers with gradient checks
- [x] Training (SGD): 62.5% on COCO validation, overfits from epoch ~20
- [ ] Person detection
- [ ] Hand detection
- [ ] Phone detection
- [ ] Pomodoro / focus-tracker integration
