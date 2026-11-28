# Squeezer - Video Compression and Metadata Removal Utility App

<p align="center">
   <img width="721" height="570" alt="squeezer ui showcase" src="https://github.com/user-attachments/assets/d45ba7f1-f626-447d-b4ff-30550081f6dc" />
</p>

Windows desktop application that compresses videos to a selected file-size limit using FFmpeg.

This application makes it trivial to target specific file size, and compress a video to the selected size (example: Compress a video to 9MB to send over discord quickly, due to discord's size limits on files)

# Download

**Download the latest Windows executable from the [Releases page](https://github.com/whisp-r/squeezer/releases/tag/release)**.

## Goals

This app is a single binary executable that can be copy pasted wherever.

Have bare-bones UI to avoid the issue of other -- more cluttered -- video editing applications

Inspired by https://github.com/KickerMix/DiscordVideoCompressor

## Development

### Prerequisites

- **Go 1.27+**
- **Windows 10/11** (uses native Win32 APIs via `windigo`)

### Build

1. **Clone the repository:**

   ```bash
   git clone https://github.com/whisp-r/squeezer.git
   cd squeezer
   ```

2. **Compile the release binary (without a console window):**

   ```powershell
   go build -ldflags="-s -w -H=windowsgui" -o squeezer.exe .
   ```

   - `-H=windowsgui` hides the background terminal window on launch.
   - `-s -w` strips debug symbols to reduce binary size.

### External Dependencies

Squeezer relies on the following CLI tools at runtime:

- `ffmpeg` & `ffprobe` (video compression and metadata stripping)
- `exiftool` (image metadata stripping)
- `caesiumclt` (image compression)
