# Go Web Application

This is a simple website written in Golang. It uses the `net/http` package to serve HTTP requests.

## Running the server

To run the server, execute the following command:

```bash
go run main.go
```

The server will start on port 8080. You can access it by navigating to `http://localhost:8080/` (or `http://localhost:8080/home`) in your web browser.

## Running with Docker

Build the image:

```bash
docker build -t lavanyaega/go-web-app:v1 .
```

Run the container:

```bash
docker run --rm -p 8080:8080 lavanyaega/go-web-app:v1
```

If port 8080 is already in use on your machine, use a different host port, for example:

```bash
docker run --rm -p 9090:8080 lavanyaega/go-web-app:v1
```

## Looks like this

![Website](static/images/golang-website.png)


