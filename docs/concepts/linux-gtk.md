# mdman on Linux: GTK

## Purpose
Explain what mdman needs from a Linux system.

## What It Is
mdman draws its interface itself, through the Go toolkit [MyGo](https://github.com/egoist/mygo). It takes the window, the clipboard, and the file dialogs from GTK 4. It does not use WebKitGTK or another web view.

## Key Behaviors
- **GTK**: Version 4.14 or later must be on the system. mdman loads it at the start, so the build does not need it.
- **Drawing**: On the GPU through Vulkan. On a system without a GPU, mdman draws on the CPU.
- **Sessions**: Wayland and X11.
- **Flatpak**: `scripts/flatpak.sh` packs mdman with the GNOME runtime, which has a new GTK. Use it on Ubuntu 22.04 and other older systems.

## Environment Variables
| Variable | Effect |
|---|---|
| `MYGO_GPU=0` | Draw on the CPU |
| `GDK_BACKEND=x11` | Use X11 (XWayland) in a Wayland session |

## Limitations
- Do not replace the GTK of your distribution to run mdman. Other programs depend on it.

## Related Topics
- [Troubleshooting: App Won't Start on Linux](../troubleshooting/app-wont-start-linux.md)
- [Install and Run](../getting-started/install-and-run.md)
