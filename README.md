# BlockSites

GoBlock is a macOS application that allows you to block and unblock websites by modifying your system's hosts file.
**Note:** This is a prototype and my first project using Go, so there may be some rough edges.

## Requirements

- macOS
- Go 1.16 or later (only for building from source)

## Installation

### Download BlockSites

[Download BlockSites.dmg](https://filebin.net/vd6hbj2qitwynttx/GoBlock.dmg)


### Using the DMG File

1. Download the `Blocksites.dmg` file from the repository.
2. Mount the disk image.
3. Run the `BlockSites` application.

### Building from Source

1. Make sure you have Go installed on your system.
2. Clone this repository
3. Build the application:

    ```sh
    go build -o blocksites main.go
    ```

4. Run the application:

    ```sh
    ./blocksites
    ```

## Usage

1. Run the `BlockSites` application.
2. Enter the website you want to block in the text field and press the `Block` button.
3. To unblock a website, select it from the list and press the `Unblock` button.

## Contributing

If you want to contribute to this project, feel free to fork the repository and submit a pull request with your changes.

## License

This project is licensed under the MIT License. See the `LICENSE` file for more details.
