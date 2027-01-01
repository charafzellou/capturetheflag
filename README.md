# Capture the flag: a beginner HTTP API challenge in Go

A small capture the flag (CTF) exercise written in Go with the standard library. You talk to an HTTP API, register a user, explore what the server offers and work your way to the flag.

The challenge lives in `api-01/`. If you want to play it, avoid reading the source code: it contains the answers.

## Requirements

Go 1.21 or later, and an HTTP client such as `curl` or Thunder Client. A dev container configuration with Go 1.21 is included.

## Start the server

This is the step for the organiser, or for you if you play alone.

```bash
git clone https://github.com/charafzellou/capturetheflag.git
cd capturetheflag/api-01
go run .
```

The server creates a `logs` directory if needed. It picks a random port between 1024 and 8191 at each launch and writes it to `logs/api.log`:

```bash
tail -n 1 logs/api.log
```

If the chosen port is already in use, the server exits; start it again. Users, points and levels are kept in memory and are lost when the server stops. Levels are tracked per username, and signing up again keeps your points. Requests are handled one at a time, and request bodies are limited to 1 MiB.

The server listens on all network interfaces, without TLS or authentication on the connection. Run it only on a network you trust.

## First requests

Replace `PORT` with the port of your server.

```bash
curl http://localhost:PORT/ping

curl -X POST http://localhost:PORT/signup -d '{"User":"alice"}'

curl -X POST http://localhost:PORT/check -d '{"User":"alice"}'
```

| Route | Method | Purpose |
| --- | --- | --- |
| `/ping` | GET | Check that the server is up |
| `/signup` | POST | Register a username of 4 to 12 characters |
| `/check` | POST | Check that a username is registered |

The rest is for you to find. Read the server's responses carefully.

## Licence

[GNU Affero General Public License v3.0](LICENSE).
