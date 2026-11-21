# Zone01 lab PC: technical description

> **Ours, not given by 01-edu.** Everything else in this folder is the subject and the audit, as given. This file is the only addition: a measured description of one Zone01 lab PC, written to judge it for this project and for the next ones.

| | |
|---|---|
| **Machine** | hostname `lab-r06-s15` |
| **Measured** | 2026-11-19, from 14:03 to about 14:50 EET (UTC+2), in a normal `student` desktop session |
| **Access** | no `sudo`. Everything read-only, except builds in scratch directories, a few temporary container images (all removed afterwards) and a 20-second CPU load |
| **Used for** | [system-monitor](../../README.md). Its docs link here: [installation guide](../installation-guide.md), [audit cases](../audit-cases.md), [edge cases](../edge-cases.md) |

**How to read the labels.** *Measured*: a command was run and its output seen. *Inferred*: deduced from a version, a file name or a config comment. *Not tested*: present or plausible, but nothing was run.

**One PC is not the fleet.** Other lab PCs may be imaged differently. Run the preflight script of [§11](#11-preflight-script) on each one and compare.

---

## 1. Verdict

| Question | Answer | Basis |
|---|---|---|
| Does system-monitor (C++17, SDL2, OpenGL, ImGui) build and run **with nothing installed**? | **Yes.** Fresh clone, `make` in 3.6 s (`-j4`), no warnings, window opens | measured |
| Is a container needed? | **No.** It works as a fallback, for a PC that lacks SDL2 | measured |
| Can anything be installed system-wide? | **No.** `sudo` asks for a password, and nobody gave one | measured |
| Can a GUI run on the screen? | Yes: native Wayland, X11 through Xwayland, or software OpenGL | measured |
| Go, Rust, Node, Python? | Toolchains are installed. Hello-world builds and runs for all four. No dependency was downloaded | measured, but no dependency fetch |
| Is the network open? | HTTPS to the common registries, yes. Ubuntu's archive was **blocked at 14:14 to 14:17 and open at 14:43**. No IPv6 | measured |
| Hardware sensors? | CPU temperature yes (`coretemp`). Fan no | measured |
| Virtual machines? | `/dev/kvm` is writable, VirtualBox and KVM modules are loaded. No VM was started | access measured, VMs not tested |
| Does my work survive? | Unknown. A config comment says "wipe-friendly" | inferred. Keep everything in git |

---

## 2. Hardware

| Part | Value | Basis |
|---|---|---|
| Machine | Lenovo `10FXS0MJ00`, DMI chassis type 3: a **desktop**, not a laptop | measured |
| CPU | Intel Core i5-6400 (Skylake), 1 socket, **4 cores, 1 thread per core**, 800 MHz to 3.3 GHz, label 2.70 GHz, L3 6 MiB. Flags include `avx2`, `sse4_2` and `vmx` | measured |
| RAM | 15.50 GiB (16,256,488 kB). No huge pages | measured |
| Swap | `/dev/zram0`, 15.5 GiB, compressed with `zstd`, priority 100. `zswap.enabled=0` on the kernel command line | measured |
| GPU | Intel HD Graphics 530 (Skylake GT2), integrated, shares system RAM | measured |
| Screen | 1920×1080 at 60 Hz, 96 DPI, no scaling | measured |
| Network | `eno1`, wired Ethernet | measured |
| Boot | UEFI: `/boot` is a 2 GB vfat partition | inferred from `efivarfs` and the mount |
| Uptime | 7 days 21 hours when measured. The `student` session began at 14:00 that day | measured |

### Storage

One 232.9 GB disk, `sda`:

| Partition | Size | Type | Mounted on | Used (measured) |
|---|---|---|---|---|
| `sda1` | 2 GB | vfat | `/boot` | 162 MB |
| `sda2` | 80.9 GB | ext4 | `/home/student` | 3.0 GB |
| `sda3` | 90 GB | ext4 | `/docker` | 90 MB |
| `sda4` | 60 GB | ext4 | `/` | 22 GB |

`/tmp` (7.8 GiB), `/dev/shm` (7.8 GiB) and `/run/user/1001` (1.6 GiB) are `tmpfs`, so they live in RAM and vanish at reboot.

**Where things land.** Your clone, build output and the Podman image store (`~/.local/share/containers`) are all on `sda2`. Each container image of this project weighed about 800 MB. `/docker` is probably the data root of a real Docker daemon run by the admin account (inferred: the `docker0` bridge exists and the partition is almost empty).

---

## 3. Operating system and software

| Item | Value |
|---|---|
| OS | CachyOS Linux, rolling release, Arch-based (`ID=cachyos`, `ID_LIKE=arch`). `PRETTY_NAME` is just `CachyOS` |
| Kernel | 7.0.1-1-cachyos, SMP PREEMPT, built 23 Apr 2026 |
| C library | glibc 2.43 |
| Init, session | systemd, `systemd-logind`, `systemd-resolved`. Desktop: GNOME on Wayland |
| Package manager | `pacman`. Repositories: `cachyos-v3`, `cachyos-core-v3`, `cachyos-extra-v3`, `cachyos`, `core`, `extra`, `multilib`. `paru` is installed and installs through `sudo`, so it is out. `flatpak` is installed too; a per-user install (`flatpak --user`) might work. Not tried |
| Shell | bash. `PATH` begins with `~/.cargo/bin`, then `/usr/local/bin`, then `/usr/bin` |
| Editor | VS Code (`/usr/bin/code`) |

### Toolchains (all measured)

| Stack | Installed | Notes |
|---|---|---|
| C / C++ | g++ and gcc 15.2.1, clang++ 22.1.3, GNU make 4.4.1, `base-devel`, `pkg-config`, `clang-format`, `clang-tidy` | g++'s default is `-std=gnu++17` (`__cplusplus` = 201703L), so C++17 needs no flag. AddressSanitizer and UBSan work: a deliberate heap overflow was caught |
| Go | go 1.26.2, `gofmt`, `gopls`, `gofumpt` (the last two in `/usr/local/bin`, put there by the lab image) | `GOPROXY=https://proxy.golang.org,direct`, `GOTOOLCHAIN=auto`, `GOPATH=~/go`. Hello world ran |
| Rust | rustup, stable `x86_64-unknown-linux-gnu`, rustc and cargo 1.100.0, in `~/.cargo/bin` | A per-user install. `cargo new` and `cargo run --offline` worked |
| Node | node v25.9.0, npm, npx | v25 is an odd-numbered release, which never becomes LTS. registry `https://registry.npmjs.org/` |
| Python | python 3.14.4, with `ssl` and `sqlite3` (3.53.0) | No `pip` or `pipx` command was found. `python3 -m pip` was not tried |
| Git | 2.54.0 | `origin` is on `platform.zone01.gr`, over HTTPS |
| Containers | Podman 5.8.2, `docker-compose`, a `docker` shim | [§7](#7-containers) |
| Virtualization | QEMU (`qemu-system-x86_64`), libvirt (`virsh`), VirtualBox (`VBoxManage`) | Modules `kvm`, `kvm_intel`, `vboxdrv` and `vboxnetflt` are loaded. `/dev/kvm` is mode 666 |

**Not installed** (searched, not found): `cmake`, `gdb`, `lldb`, `valgrind`, `ninja`, `meson`, `strace`, `ltrace`, `perf`, `shellcheck`, `buildah`, `skopeo`, `podman-compose`, Java, Ruby, PHP, `bc`, `net-tools` (`ifconfig`), `xdotool`, `wmctrl`, `grim`, `scrot`.

### Libraries with development files (`pkg-config`, measured)

| Present | Absent |
|---|---|
| `sdl2` 2.32.66 (`sdl2-compat`), `sdl3` 3.4.4, `glew`, `gl`, `glu`, `x11`, `xcb`, `wayland-client`, `gtk+-3.0` 3.24, `gtk4` 4.22, `Qt5Core` 5.15, `Qt6Core` 6.11, `vulkan` 1.4, `ncurses`, `openssl` 3.6, `libcurl` 8.19, `sqlite3`, `zlib`, `libpng`, `freetype2`, `alsa`, `libpulse`, `libzstd` | `glfw3` |

Related tools: Mesa 26.0.5, `libglvnd` 1.7.0, Xwayland 24.1.11, `mesa-utils` 9.0.0, `lm_sensors` 3.6.2, procps-ng 4.0.6. `inetutils` 2.7 is installed and gives `hostname`, but **not** `ifconfig`.

---

## 4. Account, permissions and session

| Item | Value | Basis |
|---|---|---|
| User | `student`, uid and gid 1001 | measured |
| Groups | `student`, `vboxusers`, `libvirt`, `kvm`. **Not** `docker`, `wheel` or `sudo` | measured |
| `sudo` | `sudo -n true` answers "a password is required". `pkexec` exists, not tried. No `doas` | measured |
| Home | `/home/student`, its own 80 GB partition | measured |
| Other accounts | An admin account, `sysadmin` (uid 1000), has a `systemd --user` manager running | measured |
| Session | logind session 10, seat0, `tty3`, class `user`. `who` prints `student  tty3  2026-11-19 14:00 (local)`. `Linger=no` | measured |
| Limits | open files 1,048,576, processes 63,381, stack 8 MB. The user's cgroup has `memory.max` = `max`, `pids.max` = 41,831 | measured |
| User namespaces | allowed: `kernel.unprivileged_userns_clone=1`, `user.max_user_namespaces=63381`. No SELinux, and no AppArmor restriction file | measured |
| Management | Config files carry "Managed by ansible role …" headers: `containers_rootless`, `registry_mirror`. `/usr/local/bin` also holds `lab-student-vscode-settings` and `remove-nvidia`, not opened | measured (headers) / inferred (the PC is configured centrally) |

---

## 5. Graphics and display

| Item | Value |
|---|---|
| Display stack | GNOME (mutter) on Wayland: `XDG_SESSION_TYPE=wayland`, `WAYLAND_DISPLAY=wayland-0`, and Xwayland on `DISPLAY=:0` (sockets `X0` and `X1` in `/tmp/.X11-unix`) |
| X authority | `XAUTHORITY=/run/user/1001/.mutter-Xwaylandauth.<random>`, mode 600, owned by `student` |
| GPU nodes | `/dev/dri/card1` is `root:video`, mode 660, plus an ACL for the logged-in user. `/dev/dri/renderD128` is `root:render`, mode 666 |
| OpenGL (hardware) | Mesa 26.0.5, Intel HD 530: core 4.6, compatibility 4.6, GLES 3.2. Direct rendering: yes |
| OpenGL (software) | `LIBGL_ALWAYS_SOFTWARE=1`: `llvmpipe` (LLVM 22.1.3), OpenGL 4.5 |
| SDL | `sdl2-compat` 2.32.66 on top of SDL3 3.4.4. Wayland window decorations through `libdecor` (GTK plugin) |

SDL backends, checked with a probe that asks for the same GL attributes as `main.cpp` (core profile 3.0):

| Command | Video driver | OpenGL obtained |
|---|---|---|
| default | **wayland** | 4.6 compatibility, Intel HD 530 |
| `SDL_VIDEODRIVER=x11` | x11 (Xwayland) | 4.6 compatibility, Intel HD 530 |
| `SDL_VIDEODRIVER=wayland` | wayland | 4.6 compatibility, Intel HD 530 |
| `LIBGL_ALWAYS_SOFTWARE=1` | wayland | 4.5 compatibility, `llvmpipe` |
| `env -u DISPLAY -u WAYLAND_DISPLAY -u XDG_RUNTIME_DIR` | none | `Error: No available video device`, exit 255 |

Asking for a *core 3.0* context returned a *compatibility 4.6* one. Mesa accepts that request, and Dear ImGui's `#version 130` shaders compiled with no error on stderr.

---

## 6. Kernel interfaces

| Item | Value |
|---|---|
| Processes | 283 to 291 numeric entries in `/proc` (it moves), about 1,128 threads. States seen: `I` 63, `S` about 218, `Z` 3, `R` 1 |
| Clock and pages | `CLK_TCK` 100, page size 4096 |
| `top` | procps-ng **4.0.6**: `Tasks: N total, N running, N sleep, N d-sleep, N stopped, N zombie`, and a `MiB` memory header. `sleep` = S + I |
| Temperature | `hwmon0` = `acpitz` (two inputs), `hwmon1` = **`coretemp`** (`Package id 0`, `Core 0` to `Core 3`; high 84 °C, crit 100 °C). Thermal zones: two `acpitz`, one `x86_pkg_temp`. `/sys/class/thermal/cooling_device0` exists |
| Fan | **None**: no `fan*_input`, no `pwm*`. `/proc/acpi` holds only `wakeup`; there is no `/proc/acpi/ibm` |
| Temperature under load | `coretemp` Package id 0: 31 °C idle, then 36, 40 and 41 °C at +5, +10 and +15 s of 4 `yes` loops, and 34 °C five seconds after they stopped |
| Locale | `LANG=en_US.UTF-8`, but **`LC_NUMERIC=el_GR.UTF-8`** and **`LC_TIME=el_GR.UTF-8`**: a decimal **comma** in `free`, `top` and `df`, and Greek month names in `ls -l` |
| Memory arithmetic | `free -b` used = 3,888,885,760 = (MemTotal 16,256,488 − MemAvailable 12,458,748) kB × 1024, to the byte |
| Disk arithmetic | `df -B1 /`: size 63,090,503,680 (58.76 GiB, `df -h` prints `59G`), used 22,617,542,656 (21.07 GiB, prints `22G`). `df -h` rounds **up** |

---

## 7. Containers

| Item | Value |
|---|---|
| Engine | Podman 5.8.2, **rootless**, `crun`, `overlay` storage, cgroup v2 |
| Storage | graph root `~/.local/share/containers/storage` (on `sda2`), run root `/run/user/1001/containers` |
| Sub-ids | `student:165536:65536` in `/etc/subuid` and `/etc/subgid` |
| `docker` | `/usr/local/bin/docker` is a Bash shim: for `student` it runs `exec /usr/bin/podman "$@"`, for anyone else the real `/usr/bin/docker`. Header: managed by the Ansible role `containers_rootless` |
| Registry | `/etc/containers/registries.conf.d/zone-mirror.conf` (Ansible role `registry_mirror`): `docker.io` goes first to a **pull-through cache on `127.0.0.1:5000`** (plain HTTP), then falls through to Docker Hub. `unqualified-search-registries = ["docker.io"]`. `policy.json` accepts any image |
| Pull speed | `ubuntu:26.04` (113 MB) in 10.7 s |

### Flags of the installation guide, with rootless Podman

| Flag | Accepted | Effect seen inside |
|---|---|---|
| `--userns=keep-id` | yes | `whoami` = `student`, uid 1001, files built in `/src` belong to the user |
| `--pid=host` | yes | the host's processes (287 against 284, the difference being the container) |
| `--network=host` | yes | the host's `lo`, `eno1`, `docker0` |
| `--uts=host` | yes | the host's hostname |
| `--security-opt label=disable` | yes | no effect: there is no SELinux |
| `--security-opt unmask=/proc/acpi` | yes | `/proc/acpi` shows only `wakeup`, as on the host |
| `--device /dev/dri` | yes | OpenGL 4.6 on the Intel GPU. `card1` shows as `nobody:nogroup` inside; `renderD128` works |
| X11 socket and `XAUTHORITY` mounts | yes | the window opened on the PC's screen, through X11 |
| **Not shared** | the disk | the container's `/` is an 80 GB overlay with 3.2 GB used (the `/home` partition), the host's is 59 GB with 22 GB used |

### Image builds, in order

| When | Base | Result |
|---|---|---|
| 14:14 | `ubuntu:26.04`, the guide's package list | `apt-get update` printed `Ign:` for both Ubuntu hosts and never finished. Stopped after about two minutes |
| 14:17 | `debian:trixie`, plus `libglx-mesa0` | **built in 69 s**, 837 MB. The app built and ran inside: SDL2 2.32.4, X11, OpenGL 4.6 (Mesa 25.0.7) |
| 14:44 | `ubuntu:26.04`, the guide's package list, no `libglx-mesa0` | **built in 67 s**, 803 MB. The app built and ran inside: SDL2 **2.32.10**, X11, OpenGL 4.6 (Mesa 26.0.8), procps 4.0.4. apt installed `libglx-mesa0` on its own |

---

## 8. Network

| Item | Value |
|---|---|
| Interfaces | `lo`; `eno1`, up, carries the default route through a private gateway; `docker0`, **down** (`NO-CARRIER`) but holding `172.17.0.1/16` |
| IPv6 | **none**: link-local addresses only. IPv6 connects fail at once, in about 2 ms |
| DNS | `systemd-resolved` on `127.0.0.53`, forwarding to `1.1.1.1` (the one in use), `8.8.8.8` and a private-range server that is not the gateway. Fallbacks `9.9.9.9` (Quad9) |
| Proxy | no `http_proxy`, `https_proxy` or `no_proxy` in the environment |
| Counters | `eno1` had received 2,861,193,926 bytes (2.66 GiB) and sent 55,865,612 since boot |

Reachability, as an HTTP status (`000` means no connection). All by `curl` from the PC, over IPv4:

| Host | Status | Note |
|---|---|---|
| `platform.zone01.gr` | 200 | the project's git host |
| `github.com` | 200 | |
| `registry-1.docker.io` | 401 | up. The 401 is the registry asking for a token |
| `127.0.0.1:5000` | 200 | the lab's `docker.io` cache |
| `deb.debian.org` | 200 | |
| `archive.ubuntu.com`, `security.ubuntu.com` | **000 at 14:14 to 14:17, 200 at 14:43 and after** | see F5 |
| `geo.mirror.pkgbuild.com`, `mirror.cachyos.org` | 200 | |
| `proxy.golang.org` | 200 | Go modules |
| `index.crates.io` | 200 | Rust crates |
| `registry.npmjs.org` | 200 | npm |
| `pypi.org` | 200 | Python packages |
| `speed.cloudflare.com` | 200 | 1 KB download and 1 KB upload only, for the project's N5 and N6 |

Only HTTP and HTTPS were probed. SSH, `git://` and other ports were **not tested**.

---

## 9. Findings

| ID | Finding | Evidence | Consequence |
|---|---|---|---|
| **F1** | The native build needs **nothing installed**. The starter builds with no warning and runs | fresh clone, `make`, `./monitor` stayed open until stopped, exit 0 on SIGTERM | The container is a fallback, not the default. The guide's premise ("no `sudo`, so no `libsdl2-dev`") did not hold here |
| **F2** | There is no root, so nothing can be added system-wide | `sudo` asks for a password | A missing tool must come from a container, a user-space install under `$HOME`, or be done without |
| **F3** | SDL here is `sdl2-compat` over SDL3, and it opens **Wayland** natively. X11 and software GL also work | probe: `video driver: wayland` by default | Don't force a driver. Don't rely on window positions (Wayland ignores them) |
| **F4** | Rootless Podman accepts every flag the guide uses, and a container shows the host's hostname, processes and interfaces | §7 | Path D works as written. The disk is the exception |
| **F5** | **Ubuntu's mirrors were unreachable, then reachable.** At 14:14 to 14:17 both timed out over IPv4 and IPv6, and the names resolved to Canonical's own addresses (`2620:2d:…`). At 14:43 they resolved to Cloudflare's, a CDN, and answered in under 0.4 s | build logs, repeated `curl`, `resolvectl query` | Cause unknown (a DNS or firewall change; not investigated). Don't assume the Ubuntu archive is reachable. Docker Hub (through the lab cache) and Debian answered every time. The guide builds on Ubuntu by default and offers Debian through `--build-arg BASE` |
| **F6** | There is no IPv6 | `ip -6 addr`, instant connect failures | A tool that prefers IPv6 can stall. Retry with `-4` |
| **F7** | `ifconfig` and `bc` are missing, and `sudo` is not available to add them | `command -v` | `ip -4 -br addr`, `awk`, or `ifconfig` inside the container |
| **F8** | The locale prints a decimal comma, and `df -h` rounds **up** | `free -h` printed `3,7Gi`; 21.07 GiB used printed `22G` | Compare with `LC_ALL=C`, and use `df -BM /`. Otherwise an auditor sees a false mismatch |
| **F9** | `top` differs by version: 4.0.6 here prints `sleep` and `d-sleep`, while 4.0.4 (the laptop, and the Ubuntu image) prints `sleeping` | `top -bn1`, and the same command inside the Ubuntu image | Never parse `top`'s wording. Compare the **total** only |
| **F10** | `hwmon0` is `acpitz` (27.8 °C), not the CPU. The CPU is `hwmon1` = `coretemp` (33 °C at the same moment). There is no fan | `sensors`, `/sys/class/hwmon` | Find sensors by their `name` file, never by number. Fan shows `not available` |
| **F11** | `eno1` is already past 2 GB and past the range of an `int` | 2,861,193,926 received bytes | The starter's `int` counters overflow on this PC today, and the 2 GB bar is full from the start. For the audit watch the **text**, not the bar |
| **F12** | `docker0` is down but has an IPv4 address | `ip -4 -br addr`, and `ifconfig` in the container | A down interface can still be in the IPv4 list |
| **F13** | The home partition holds the repo **and** the image store, about 800 MB per image | `df`, `podman images` | Remove test images (`podman rmi`) when done |
| **F14** | The PC is configured by Ansible, and a header says "wipe-friendly" | file headers, not opened further | Don't edit under `/etc` or `/usr/local`. Push work to git often |
| **F15** | There is no `gdb`, `valgrind` or `cmake`. AddressSanitizer and UBSan **do** work | tool search, and a sanitizer build that caught a heap overflow | The `-fsanitize=address,undefined` plan of issue 19 is feasible. `make` is enough for this project, but a CMake project would not build as is |

---

## 10. Judging a project against this PC

What to check before starting a project, by kind. "Verified" means exercised on this PC; the rest comes from installed versions only.

| Project kind | Verdict | What to know |
|---|---|---|
| **C or C++, make** | Verified | g++ 15, make, clang, sanitizers. No `gdb`, `valgrind` or `cmake` |
| **C or C++ with SDL2, OpenGL, ImGui** | Verified | The build needs nothing. `sdl2-config` gives 2.32.66 |
| **Other GUI toolkits** (GTK 3 and 4, Qt 5 and 6, Vulkan, GLEW) | Headers present, not built | `glfw3` is absent. Apps run on Wayland |
| **Go** | Hello world verified | go 1.26, `gopls`. `proxy.golang.org` answered. A module download was not tried |
| **Rust** | Hello world verified, offline | per-user rustup, stable 1.100. `index.crates.io` answered. A crate download was not tried |
| **Node** | `node -e` verified | v25, an odd release. npm's registry answered. An install was not tried |
| **Python** | `python3 -c` verified | 3.14. No `pip` command: try `python3 -m pip` or a venv |
| **Programs that read `/proc` and `/sys`** | Verified (this project) | procps 4.0.6 and a Greek numeric locale change how standard tools print |
| **Containers** | Verified | Rootless Podman. Host namespaces and the display can be shared. Docker Hub through a cache |
| **Needs root, a daemon or a kernel module** | Not possible | no `sudo`. Podman is daemonless |
| **Virtual machines** | Access only | `/dev/kvm` is usable, VirtualBox and libvirt are there. Nothing was started |
| **Needs a tool from the "not installed" list** | Plan a workaround | container, user-space build under `$HOME`, or do without |

### Questions to answer for each new project

1. Which tools and `-dev` packages does the build need? Compare with §3: they can't be added.
2. Does anything read a **numeric locale**, a tool's text output or a fixed sensor number? Use `LC_ALL=C` and find by name.
3. Does it need a **registry or mirror** that was only intermittently reachable (F5)? Name a second source.
4. Does it open a **window**? Wayland is native here. A container needs the X11 socket and `XAUTHORITY`.
5. Does it write **large files**? Home has 73 GB free; images and caches count against it.
6. Is the result **reproducible on your own machine**? Pin versions in a container, or record them as this file does.

---

## 11. Preflight script

Read-only, installs nothing, needs no `sudo`. It prints one line per fact, and takes about 11 seconds, most of it the network probes. Save it as `zone01-preflight.sh` and run `bash zone01-preflight.sh`, on this PC and on any other.

```bash
#!/usr/bin/env bash
# zone01-preflight.sh - read-only survey of a Zone01 lab PC.
# Installs nothing, writes nothing, needs no sudo. Run: bash zone01-preflight.sh
# The only network traffic is one short HEAD-style request per host in the last section.

have() { command -v "$1" >/dev/null 2>&1; }
row()  { printf '%-20s %s\n' "$1" "$2"; }
first() { "$@" 2>&1 | head -1; }
tool() { # tool <label> <command> [version args...]
  local label=$1 cmd=$2; shift 2
  if have "$cmd"; then row "$label" "$(first "$cmd" "${@:---version}")"; else row "$label" "MISSING"; fi
}

echo "== machine"
row host      "$(hostname)"
row os        "$(. /etc/os-release 2>/dev/null; echo "${PRETTY_NAME:-unknown}") | kernel $(uname -r) | $(uname -m)"
row hardware  "$(cat /sys/class/dmi/id/sys_vendor 2>/dev/null) $(cat /sys/class/dmi/id/product_name 2>/dev/null) (chassis type $(cat /sys/class/dmi/id/chassis_type 2>/dev/null))"
row cpu       "$(grep -m1 'model name' /proc/cpuinfo | cut -d: -f2 | xargs) | $(nproc) cpus"
row memory    "$(awk '/MemTotal/{printf "%.1f GiB RAM", $2/1048576} /SwapTotal/{printf " | %.1f GiB swap", $2/1048576}' /proc/meminfo)"
row disk      "/ $(df -h --output=size,used,source / | tail -1 | xargs) | home $(df -h --output=size,used,source "$HOME" | tail -1 | xargs)"
row uptime    "$(uptime -p)"

echo "== account"
row user      "$(id -un) uid=$(id -u) | groups: $(id -Gn | tr ' ' ',')"
if sudo -n true 2>/dev/null; then row sudo "passwordless"; else row sudo "needs a password, or absent"; fi
row locale    "LANG=$LANG LC_NUMERIC=${LC_NUMERIC:-unset} LC_TIME=${LC_TIME:-unset}"

echo "== session and graphics"
row session   "type=${XDG_SESSION_TYPE:-?} desktop=${XDG_CURRENT_DESKTOP:-?} DISPLAY=${DISPLAY:-unset} WAYLAND_DISPLAY=${WAYLAND_DISPLAY:-unset}"
row who       "$(who | head -1 | tr -s ' ')"
if have glxinfo; then row opengl "$(glxinfo -B 2>/dev/null | awk -F': ' '/OpenGL renderer|OpenGL core profile version/{printf "%s | ", $2}')"; else row opengl "glxinfo missing"; fi
row dri       "$(ls /dev/dri 2>/dev/null | tr '\n' ' ')"

echo "== toolchains"
tool gcc      g++
tool make     make
tool git      git
tool clang    clang++
tool go       go version
tool rust     rustc
tool cargo    cargo
tool node     node
tool python   python3
tool cmake    cmake
tool gdb      gdb
tool valgrind valgrind
if have sdl2-config; then row sdl2 "$(sdl2-config --version) (headers: $([ -e /usr/include/SDL2/SDL.h ] && echo yes || echo no))"; else row sdl2 "MISSING"; fi

echo "== containers"
tool podman   podman
row docker    "$(have docker && { head -3 "$(command -v docker)" | grep -q podman && echo "present (shim to podman)" || first docker --version; } || echo MISSING)"
if have podman; then row podman-info "rootless=$(podman info --format '{{.Host.Security.Rootless}}' 2>/dev/null) runtime=$(podman info --format '{{.Host.OCIRuntime.Name}}' 2>/dev/null) driver=$(podman info --format '{{.Store.GraphDriverName}}' 2>/dev/null)"; fi
row mirror    "$(ls /etc/containers/registries.conf.d/ 2>/dev/null | tr '\n' ' ')"

echo "== audit tools"
for t in top free df who hostname ifconfig ip ss bc awk sensors; do have "$t" && s=ok || s=MISSING; printf '%s=%s ' "$t" "$s"; done; echo
row procps    "$(LC_ALL=C top -bn1 2>/dev/null | sed -n 2p | cut -c1-100)"

echo "== sensors"
for h in /sys/class/hwmon/hwmon*; do [ -e "$h/name" ] && printf '%s=%s ' "$(basename "$h")" "$(cat "$h/name")"; done; echo
row fan       "$(ls /sys/class/hwmon/*/fan*_input 2>/dev/null | wc -l) fan input(s) | /proc/acpi/ibm: $([ -d /proc/acpi/ibm ] && echo yes || echo no)"

echo "== network reachability (HTTP status, 000 = blocked)"
probe() { printf '%-28s %s\n' "$1" "$(curl -s -o /dev/null -w '%{http_code}' --max-time 6 "$2" 2>/dev/null)"; }
{
  probe "platform.zone01.gr"       https://platform.zone01.gr/
  probe "github.com"               https://github.com/
  probe "docker hub (401 = up)"    https://registry-1.docker.io/v2/
  probe "deb.debian.org"           https://deb.debian.org/
  probe "archive.ubuntu.com"       http://archive.ubuntu.com/ubuntu/
  probe "arch mirror"              https://geo.mirror.pkgbuild.com/
  probe "proxy.golang.org"         https://proxy.golang.org/
  probe "crates.io index"          https://index.crates.io/config.json
  probe "registry.npmjs.org"       https://registry.npmjs.org/
  probe "pypi.org"                 https://pypi.org/simple/
} 2>/dev/null
```

### Reference output on `lab-r06-s15`, 2026-11-19, 14:43

```text
== machine
host                 lab-r06-s15
os                   CachyOS | kernel 7.0.1-1-cachyos | x86_64
hardware             LENOVO 10FXS0MJ00 (chassis type 3)
cpu                  Intel(R) Core(TM) i5-6400 CPU @ 2.70GHz | 4 cpus
memory               15.5 GiB RAM | 15.5 GiB swap
disk                 / 59G 22G /dev/sda4 | home 80G 3,0G /dev/sda2
uptime               up 1 week, 21 hours, 23 minutes
== account
user                 student uid=1001 | groups: student,vboxusers,libvirt,kvm
sudo                 needs a password, or absent
locale               LANG=en_US.UTF-8 LC_NUMERIC=el_GR.UTF-8 LC_TIME=el_GR.UTF-8
== session and graphics
session              type=wayland desktop=GNOME DISPLAY=:0 WAYLAND_DISPLAY=wayland-0
who                  student tty3 2026-11-19 14:00 (local)
opengl               Mesa Intel(R) HD Graphics 530 (SKL GT2) | 4.6 (Core Profile) Mesa 26.0.5-arch2.4 |
dri                  by-path card1 renderD128
== toolchains
gcc                  g++ (GCC) 15.2.1 20260209
make                 GNU Make 4.4.1
git                  git version 2.54.0
clang                clang version 22.1.3
go                   go version go1.26.2-X:nodwarf5 linux/amd64
rust                 rustc 1.100.0 (0ef1bc386 2026-11-09)
cargo                cargo 1.100.0 (3acc79c0c 2026-11-05)
node                 v25.9.0
python               Python 3.14.4
cmake                MISSING
gdb                  MISSING
valgrind             MISSING
sdl2                 2.32.66 (headers: yes)
== containers
podman               podman version 5.8.2
docker               present (shim to podman)
podman-info          rootless=true runtime=crun driver=overlay
mirror               00-shortnames.conf zone-mirror.conf
== audit tools
top=ok free=ok df=ok who=ok hostname=ok ifconfig=MISSING ip=ok ss=ok bc=MISSING awk=ok sensors=ok
procps               Tasks: 291 total, 2 running, 286 sleep, 0 d-sleep, 0 stopped, 3 zombie
== sensors
hwmon0=acpitz hwmon1=coretemp
fan                  0 fan input(s) | /proc/acpi/ibm: no
== network reachability (HTTP status, 000 = blocked)
platform.zone01.gr           200
github.com                   200
docker hub (401 = up)        401
deb.debian.org               200
archive.ubuntu.com           200
arch mirror                  200
proxy.golang.org             200
crates.io index              200
registry.npmjs.org           200
pypi.org                     200
```

The script reads `LC_NUMERIC` as set, so `df` prints `3,0G` with a comma here. Run it with `LC_ALL=C bash zone01-preflight.sh` for dots.

---

## 12. Not verified

- **Other lab PCs.** Only `lab-r06-s15` was measured.
- **The finished app.** The starter shows three empty panels. No audit case was run end to end.
- **A screenshot.** The window was confirmed open (the process stayed alive, no GL or shader error, clean exit), but the screen was not captured, to avoid recording the whole desktop.
- **Ubuntu's mirror outage.** Its start, end and cause are unknown. It was seen at 14:14 to 14:17 and found gone at 14:43; it was not watched in between.
- **A native `ifconfig`.** Downloading a package binary to run it was not done. `ifconfig` was only seen in the containers.
- **Dependency downloads** for Go, Rust, Node and Python, and `python3 -m pip`.
- **Ports other than 80 and 443**, including SSH to the git host.
- **Virtual machines**, `pkexec`, GTK and Qt builds.
- **A `D`-state process.** None existed, so top's `d-sleep` = D is expected, not seen.
- **`swapoff`**: it needs `sudo`.
- **Persistence**: whether files under `/home/student` survive a reboot or a re-image.

## 13. Verification log

Times are EET, 2026-11-19.

| Check | How | Result |
|---|---|---|
| Native build | `git clone` to a scratch dir, `make -j4` | exit 0, no warnings, 3.6 s |
| Native run | `./monitor` for 4 s, then SIGTERM | alive, Wayland libraries loaded, exit 0, no stderr |
| Backends and GL | probe program, four environments, plus all display variables unset | §5 |
| Starter's identity code | `getlogin`, `getpwuid`, `$USER`, `gethostname`, `CPUinfo()`, `statvfs("/")`, with and without a terminal | all `student`; CPU string identical to `/proc/cpuinfo`; no differences |
| Task counts | `/proc` census against `top -bn1`, twice | 279 `sleep` against 218 S + 63 I |
| Memory and disk | `/proc/meminfo` against `free -b`; `df -B1` against `statvfs` | exact for memory; `df -h` rounds up |
| Sensors | `sensors`, `/sys/class/hwmon`, `/sys/class/thermal`, a 20 s load | §6 |
| Podman flags | the guide's `podman run` with `ubuntu:26.04` | §7 |
| Image builds | three full builds, as listed, and two tiny ones for `ARG BASE` | §7 |
| `ARG BASE` | two builds that print `/etc/os-release` | Ubuntu 26.04.1 by default, Debian 13 with the override |
| Reachability | `curl` to 14 hosts, repeated for the Ubuntu ones, plus `resolvectl query` | §8 |
| Toolchains | `--version`, and a hello world each for Go, Rust, Node, Python and C++ | all ran |
| Sanitizers | `-fsanitize=address,undefined` on a clean and a faulty program | ran; the fault was reported |
| Dev libraries | `pkg-config --exists` on 24 names | §3 |
| Clean-up | `podman rmi`, `git status` | no images left, repo untouched |
