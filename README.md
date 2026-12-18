# campfire-tools

[![Ko-fi](https://img.shields.io/badge/Ko--fi-Support%20me-FF5E5B?logo=ko-fi&logoColor=white)](https://ko-fi.com/topi3141)

Campfire Tools is a collection of tools designed to help Community Ambassadors with various tasks related to community management, event organization, and engagement.

## Features

- **Raffles**: Easily run raffles at https://campfire-tools.topi.wtf/raffles
- **Event Checkin Export**: Export event check-in data at https://campfire-tools.topi.wtf/export

## Development

A docker compose file is provided for local development and testing. To run locally use the command `docker compose up -d --build` and view the site at `localhost:8085`

### Website

The website is a Nuxt app in `frontend/`. `nuxt generate` builds it into static files, which the Go binary embeds and serves (see `frontend/embed.go`). The website talks to the backend through the API under `/api/web`, which uses the login session.

To work on it, run the backend without the embedded website and the Nuxt dev server next to it:

```sh
go run -tags dev . -config config.toml
cd frontend && npm install && npm run dev
```

The dev server forwards `/api`, `/images`, `/auth` and the login to `CAMPFIRE_TOOLS_BACKEND_URL` (default `http://127.0.0.1:8085`). Builds with `-tags dev` send page requests to the dev server (`CAMPFIRE_TOOLS_WEBSITE_URL`, default `http://localhost:3000`), so the Discord login, which comes back to the backend, ends on the dev server. With `dev = true` in the config they also have `/auth/dev-login`, which logs in as the first admin of the config without Discord. To build a binary with the website, run `npm run embed` in `frontend/` first, which copies the website to `frontend/dist`.

A second server on the same database, like a dev server next to a running one, should set `no_background_jobs = true`, so only one of them imports clubs and events.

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
