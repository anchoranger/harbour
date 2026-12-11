Harbour
=======

The backend server for the Anchoranger port management and information system (PMIS)

<small>This project is part of a final year project prototype for a port management and information system (PMIS).</small>

Initializing
============

Git clone the project and update all the submodules.

```shell
git clone https://github.com/anchoranger/harbour.git
cd harbour
git submodule update --init --recursive
```

Developing
==========

### Prerequisite

Install 
- [Docker](https://www.docker.com/)
- [Go](https://go.dev/)
- [Buf CLI](https://buf.build/docs/cli/installation/)
- [sqlc](https://docs.sqlc.dev/en/latest/overview/install.html)
- [Golangci-lint](https://golangci-lint.run/docs/welcome/install/local/)

Configure the environment variables into a `.env` file. See [`.env.example`](.env.example) as the template for the variables.

### Usage

1. Start the database and Redis service with docker compose.
   ```shell
   docker compose -f docker-compose.yml -f docker-compose.yml up -d
   ```
2. Install all the required go dependencies
   ```shell
   go mod download
   ```
3. Compile the protocol buffers
   ```shell
   buf plugin update ./proto
   buf generate
   ```
4. Run the server
   ```shell
   set -a
   source .env
   go run github.com/anchoranger/harbour/cmd/main server localhost:8080
   ```
   > Use 0.0.0.0 instead of localhost if the server is connected from other IP addresses. (ie. not from localhost)

The server will then be accessible on localhost:8080.

### Before pushing

1. Tidy dependencies
    ```shell
    go mod tidy
    ```
2. Run unit tests
    ```shell
    go test -v ./...
    ```
3. Run linters to check for errors and code smells
    ```shell
    buf lint
    golangci-lint run
    ```

Production
==========

### Prerequisite

Install [Docker](https://www.docker.com/).

Configure the environment variables into a `.env` file. See [`.env.example`](.env.example) as the template for the variables.

### Usage

Run all the services with docker compose.

```shell
docker compose up -d
```

The server will then be accessible on localhost:8080.

Alternatively, [anchoranger/harbour-terraform](https://github.com/anchoranger/harbour-terraform) contains a terraform template for deploying to AWS.

License
=======

This project is licensed under [GNU GPL v3](https://choosealicense.com/licenses/gpl-3.0/). See [LICENSE](LICENSE).
