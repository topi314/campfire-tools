# campfire-tools

[![Ko-fi](https://img.shields.io/badge/Ko--fi-Support%20me-FF5E5B?logo=ko-fi&logoColor=white)](https://ko-fi.com/topi3141)

Campfire Tools is a collection of tools designed to help Community Ambassadors with various tasks related to community management, event organization, and engagement.

## Features

- **Raffles**: Easily run raffles at https://campfire-tools.topi.wtf/raffle
- **Event Checkin Export**: Export event check-in data at https://campfire-tools.topi.wtf/export

## Development

A docker compose file is provided for local development and testing. To run locally use the command `docker compose up -d --build` and view the site at `localhost:8085`

### Wrapped music

The compose file mounts the `music` folder to `/var/lib/music`. To offer its audio files next to the built-in music in the Wrapped editor, set this in `config.toml` and restart once:

```toml
[wrapped]
music_dir = "/var/lib/music"
```

After that, files can be added or removed without a restart. The file name without its extension is shown as the track name. Only add tracks you have the rights to use.

## License

This project is licensed under the [Apache License 2.0](LICENSE).

## Contributing

Contributions are welcome, but for bigger changes, please open an issue first to discuss what you would like to change.

## Contact

- [Discord](https://discord.gg/sD3ABd5)
- [Matrix](https://matrix.to/#/@topi:topi.wtf)
- [Twitter](https://twitter.com/topi314)
- [Email](mailto:hi@topi.wtf)
