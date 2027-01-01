# App Won't Start on Linux

## Symptom
`mdman` shows no window, or prints an error in the terminal.

## Verified Cause(s)

| Cause | Evidence |
|---|---|
| GTK is older than 4.14 | The terminal shows `GTK 4.6.9 is too old` |
| mdman is already open | The command ends without an error, and the open window comes to the front |

## Diagnostic Checks
1. Start mdman in a terminal and read the output.
2. Check the version of GTK. On Debian and Ubuntu: `apt policy libgtk-4-1`.
3. Check that the file is complete: `mdman -version`. This command needs no GTK.

## Corrective Actions

### Action 1: Get a New GTK
- Ubuntu 24.04, Debian 13, and newer systems: `sudo apt install libgtk-4-1`.
- Older systems: Build the Flatpak with `scripts/flatpak.sh` (see [Install and Run](../getting-started/install-and-run.md)). Do not replace the GTK of the system.

### Action 2: Draw without the GPU
When the window is black or has damaged parts, a graphics driver can be the cause:
```bash
MYGO_GPU=0 mdman
```

### Action 3: Use X11
In a Wayland session:
```bash
GDK_BACKEND=x11 mdman
```

## Escalation
Report at [GitHub Issues](https://github.com/FanSoftLab/mdman/issues). Add the output of the terminal, the distribution, the version of GTK, the graphics card, and `echo $XDG_SESSION_TYPE`.

## Related Topics
- [Concept: mdman on Linux](../concepts/linux-gtk.md)
- [Install and Run](../getting-started/install-and-run.md)
