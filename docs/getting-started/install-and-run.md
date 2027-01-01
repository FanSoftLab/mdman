# Install and Run mdman

## Goal
Install mdman on your system and start it.

## Prerequisites
- Windows, macOS 13 or later, or Linux.
- Linux only: GTK 4.14 or later. Ubuntu 24.04 and Debian 13 have it. Ubuntu 22.04 does not: use the Flatpak (Option 3).
- For a build from source: Go 1.27 or later. No C compiler and no Node.js are necessary.

## Procedure

### Option 1: Download a Release
1. Go to the [Releases page](https://github.com/FanSoftLab/mdman/releases).
2. Download the file for your system:
   - Windows: `mdman-windows-amd64.exe`.
   - Debian, Ubuntu: `mdman-linux-amd64.deb`. Install it with `sudo apt install ./mdman-linux-amd64.deb`.
   - Fedora, openSUSE: `mdman-linux-amd64.rpm`.
   - Other Linux: `mdman-linux-amd64.tar.gz`. Extract it and run `install.sh`.
   - macOS: There is no file yet. Use Option 2.
   - Linux without an installation: `mdman-linux-amd64`. Make it executable with `chmod +x`.
3. Start mdman.

### Option 2: Build from Source
1. Clone the repository:
   ```bash
   git clone https://github.com/FanSoftLab/mdman.git
   cd mdman
   ```
2. Run it:
   ```bash
   go run . file.md
   ```
3. Build the release files. They go to `./dist/`:
   ```bash
   ./build.sh
   ./build.sh -os linux,windows -arch amd64 -v 0.1.0
   ```

### Option 3: Flatpak for an Older Linux
1. Install the GNOME runtime:
   ```bash
   flatpak install flathub org.gnome.Platform//51
   ```
2. Build and install mdman for the current user:
   ```bash
   scripts/flatpak.sh
   ```
3. Start it:
   ```bash
   flatpak run com.fansoftlab.mdman file.md
   ```

At its first start, the Flatpak copies the settings of an mdman that is installed without Flatpak.

## Expected Result
The mdman window opens with an empty **note**, or with the **tabs** of the last session.

## Verification
- The window title ends with "mdman".
- The **toolbar** shows the formatting buttons.
- Without a **workspace**, the **sidebar** shows the button **Open folder**.

## Recovery / Common Errors

| Error / Situation | Cause | Corrective Action |
|---|---|---|
| `GTK 4.6.9 is too old` | The system has a GTK older than 4.14 | Use the Flatpak (Option 3) |
| The window does not open on Linux | See the troubleshooting topic | [App Won't Start on Linux](../troubleshooting/app-wont-start-linux.md) |

## Limitations
- The Flatpak has its own `/tmp` folder. Files in the `/tmp` of the system are not available to it.
- There is no AppImage.
- The files are not signed. Windows can show a warning at the first start: select **More info**, and then **Run anyway**.

## Related Topics
- [Open Your First Folder](open-first-folder.md)
- [Create Your First Note](create-first-note.md)
- [CLI and Build Reference](../reference/cli-build-reference.md)
