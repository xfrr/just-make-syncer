# Just Make Sync

[![Build and Test](https://github.com/xfrr/just-make-syncer/actions/workflows/go.yml/badge.svg)](https://github.com/xfrr/just-make-syncer/actions/workflows/go.yml)

Just Make Sync is a simple tool to synchronize Justfile and Makefile. It allows you to keep both files in sync with each other, so you can use either one without worrying about the other.

## Installation

Run the following command to install Just Make Sync:

```bash
go install github.com/xfrr/just-make-sync@latest
```

## Usage

To synchronize Justfile and Makefile, run the following command:

```bash
just-make-sync sync
```

> This will read the Justfile and Makefile in the current directory and synchronize them. If there are any differences between the two files, Just Make Sync will update the Makefile to match the Justfile.

To use custom source and destination paths, pass flags:

```bash
just-make-sync sync --justfile path/to/Justfile --makefile path/to/Makefile
```

To see the available options, run:

```bash
just-make-sync --help
```

## License

Just Make Sync is licensed under the MIT License. See the [LICENSE](LICENSE) file for more information.

## Contributing

Contributions are welcome! If you have any ideas for new features or improvements, please open an issue or submit a pull request.
