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

## Usage

```sh
go run ./cmd/deskwatch
```

```
motion: yes  score: 0.043
```

The score is the fraction of pixels that changed since the previous frame. Press
Ctrl+C to stop.

| Flag               | Default | Meaning                                              |
|--------------------|---------|------------------------------------------------------|
| `-device`          | `0`     | camera index or name                                 |
| `-pixel-threshold` | `20`    | brightness change that counts a pixel as changed     |
| `-score-threshold` | `0.01`  | fraction of changed pixels that counts as motion     |
| `-hold`            | `8`     | frames that motion stays reported after it stops     |

If sitting still reports motion, raise `-pixel-threshold`. If small movements are
missed, lower `-score-threshold`.

## How it works

ffmpeg captures the camera and pipes raw 320x180 grayscale frames at 15 fps.
Each frame is subtracted from the previous one. The median difference is removed
so that lighting changes do not count, and the pixels that still differ by more
than the threshold make up the score.

## Collecting training data

The detectors learn from labelled webcam frames. `collect` records a round of
frames for one label:

```sh
go run ./cmd/collect -label person/yes -n 200 -every 500ms
```

```
Recording 200 frames for person/yes in 3… 2… 1…
person/yes: 57/200
```

Sit at your desk for `person/yes`; leave the picture for `person/no`. Ctrl+C
stops early and keeps every frame saved so far. At the end `collect` lists how
many frames each label has.

Frames are stored as 320x180 grayscale PNG files, one folder per label:

```
data/person/yes/20261217-153012-0001.png
data/person/no/...
```

To fix a wrong label, move or delete the file. `data/` is ignored by git: the
frames show you and stay on your machine.

Good data matters more than a clever network:

- **Variety:** record several rounds at different times of day, with the light
  on and off, in different clothes and positions. Otherwise the network may
  learn "blue jumper means person".
- **Balance:** keep roughly as many frames per label. With 90% "yes", always
  answering "yes" is already 90% right.
- **Amount:** 300 to 500 frames per label are a good start.

| Flag      | Default | Meaning                          |
|-----------|---------|----------------------------------|
| `-label`  |         | folder for the frames (required) |
| `-n`      | `200`   | number of frames to record       |
| `-every`  | `500ms` | pause between frames             |
| `-device` | `0`     | camera index or name             |
| `-dir`    | `data`  | root folder of the dataset       |

## Using COCO photos

Recording thousands of frames yourself takes a while. The validation set of
[COCO](https://cocodataset.org) has 5,000 photos with marked people, which
`cmd/coco` turns into frames in the same format as `collect` records.

Download and unpack the photos and annotations (about 1 GB; the server can be
slow, and `-C -` resumes an interrupted download):

```sh
mkdir -p data/raw/coco && cd data/raw/coco
curl -L -C - -# -O http://images.cocodataset.org/zips/val2017.zip
curl -L -C - -# -O http://images.cocodataset.org/annotations/annotations_trainval2017.zip
unzip -q val2017.zip
unzip -q annotations_trainval2017.zip annotations/instances_val2017.json
cd ../../..
```

Then convert them:

```sh
go run ./cmd/coco
```

```
converted 5000/5000
Done in 2.7s:
  person/yes    2454
  person/no     2377
  skipped        169  (only people too small to count)
```

Each photo is cropped to 16:9, labelled, turned grey and shrunk to 320x180.
A person counts if they cover at least 0.5% of the crop; photos with only
smaller people are skipped rather than labelled "no person". The frames go to
`data/coco/person/{yes,no}`, apart from your own frames, and keep COCO's
number as their name. Running the command again only adds missing frames.

COCO's annotations are CC BY 4.0, but every photo has its own licence, many
of them non-commercial. Fine for learning; do not publish the frames.

| Flag           | Default                                          | Meaning                                       |
|----------------|--------------------------------------------------|-----------------------------------------------|
| `-annotations` | `data/raw/coco/annotations/instances_val2017.json` | COCO annotation file                        |
| `-images`      | `data/raw/coco/val2017`                          | folder of the COCO photos                     |
| `-out`         | `data/coco`                                      | root folder for the frames                    |
| `-min-area`    | `0.005`                                          | fraction a person must cover to count         |
| `-limit`       | `0`                                              | convert at most this many photos (0: all)     |
| `-workers`     | number of CPU cores                              | photos converted at the same time             |

## Training

`train` teaches the person network from the frames in `data/coco` and
`data` and saves the best weights to `person.model`:

```sh
go run ./cmd/train
```

```
data/coco   4831 frames (2454 yes, 2377 no): 3865 training, 966 validation
epoch  1/30  train loss 0.700  val loss 0.675  val acc  55.9%  1.6s  best
...
best validation accuracy 62.5%
saved person.model
```

Each source keeps 20% of its frames for validation; the network never trains
on them, so their accuracy shows how it does on frames it has not seen.
After every epoch the weights with the best validation accuracy are kept.

The network turns a 72x40 grey frame into "person" or "no person": three
rounds of 3x3 convolution, ReLU and 2x2 max pooling, then one dense layer,
about 8,800 weights in all. Training uses plain SGD with mini-batches of 32,
mirrors frames at random, and spreads every batch over all CPU cores (about
10 times faster than one core).

**Current result: 62.5% on COCO.** From about epoch 20 the training loss keeps
falling while the validation loss rises: the network starts memorising its
3,865 training frames. More frames, above all your own webcam frames, are the
main way to improve.

| Flag       | Default          | Meaning                                    |
|------------|------------------|--------------------------------------------|
| `-data`    | `data/coco,data` | comma-separated data folders               |
| `-task`    | `person`         | task folder inside each data folder        |
| `-epochs`  | `30`             | passes over the training frames            |
| `-lr`      | `0.05`           | learning rate                              |
| `-batch`   | `32`             | frames per weight update                   |
| `-flip`    | `true`           | mirror training frames at random           |
| `-workers` | CPU cores        | frames processed at the same time          |
| `-val`     | `0.2`            | fraction of frames kept for validation     |
| `-seed`    | `1`              | random seed; the same seed repeats a run   |
| `-out`     | `person.model`   | model file to write                        |

## Tests

```sh
go test ./...
```

The tests need neither ffmpeg nor a camera.
