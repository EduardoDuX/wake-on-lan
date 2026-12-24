# wake-on-lan 💤⚡

A tiny command line tool, written in Go, that wakes up a computer on your local network. No need to get up and press the power button!

It sends a [Wake-on-LAN](https://en.wikipedia.org/wiki/Wake-on-LAN) "magic packet" to the whole network, and the machine with the matching MAC address powers on.

## Requirements

- [Go](https://go.dev/dl/) 1.27.5 or newer
- A target computer with Wake-on-LAN enabled

## Installation

```bash
git clone https://github.com/EduardoDuX/wake-on-lan.git
cd wake-on-lan
go build -o wol
```

Or install it into your Go bin directory, so you can run `wol` from anywhere (make sure that directory is in your `PATH`):

```bash
go install .
```

## Usage

```bash
./wol --mac AA:BB:CC:DD:EE:FF
```

| Flag     | Description                            | Required |
|----------|----------------------------------------|----------|
| `--mac`  | MAC address of the computer to wake up | Yes      |
| `--help` | Show the help message                  | No       |

The command prints nothing when the packet is sent successfully.

## Setting up the target computer

1. **BIOS/UEFI:** enable the Wake-on-LAN option (it may be called "Power On By PCI-E" or similar).
2. **Operating system:** allow the network adapter to wake the computer.
   - Linux: check with `sudo ethtool <interface>` and enable with `sudo ethtool -s <interface> wol g`. This may reset after a reboot.
   - Windows: in Device Manager, open the network adapter and check the options under *Power Management* and *Advanced*.
3. **Find the MAC address:** use `ip link` on Linux, `ipconfig /all` on Windows or `ifconfig` on macOS.

## How it works

A magic packet is 102 bytes long: 6 bytes of `0xFF` followed by the target MAC address repeated 16 times. `wol` sends it over UDP to the broadcast address `255.255.255.255`, port `9`.

## Troubleshooting

- Both computers must be on the same local network. This broadcast does not cross routers.
- A wired (Ethernet) connection on the target is the most reliable option.
- If you have several network interfaces (a VPN, for example), the packet may leave through the wrong one.
- A successful run only means the packet was sent, not that the computer woke up.

## Built with

- [Go](https://go.dev/)
- [Cobra](https://github.com/spf13/cobra)

## Author

Eduardo Zaffari Monteiro ([eduardozaffarimonteiro@gmail.com](mailto:eduardozaffarimonteiro@gmail.com))

## License

This project is licensed under the [MIT License](LICENSE).
