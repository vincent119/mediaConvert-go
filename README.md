# media Convert for go

- Requirements

```bash
- AWS CLI installed and configured
- Golang 1.20 or higher (tested on Go 1.20+)
```

- Install Go (recommended specific version)

```bash
brew install go@1.20
```

- Build the binary executable

```bash
GOARCH=arm64 go build -o ./mediaConvert ./cmd


GOARCH=amd64 GOOS=linux go build -o ./mediaConvert ./cmd
```

Or run the program directly with arguments

```bash
go run ./cmd/main.go  -e uat -p "2025-03-06_001/B012-龙王令之万古龙帝" -m "中文视频-无字幕版"  -i 99999

```

- Common macOS error when running the binary

```bash
 zsh: operation not permitted: ./mediaConvert
```

- Check if the binary is quarantined by macOS:

```bash

xattr ./mediaConvert

```

If you see:

```bash
com.apple.quarantine
```

Remove the quarantine attribute:

```bash

xattr -d com.apple.quarantine ./mediaConvert

```

### Argument Description

| Argument                 | Description                                     |
| ------------------------ | ----------------------------------------------- |
| `-e` or `--env`          | Environment (e.g., `prod`, `uat`)               |
| `-p` or `--S3-prefix`    | S3 Prefix (source folder path in the S3 bucket) |
| `-m` or `--media-prefix` | Media Prefix (video type or description)        |
| `-i` or `--theater-id`   | Theater ID (task or project identifier)         |
| `-d` or `--debug`        | Enable debug mode                               |
