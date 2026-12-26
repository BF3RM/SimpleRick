# syntax=docker/dockerfile:1

## Build
FROM golang:1.27.5-trixie AS build

WORKDIR /src

COPY go.mod ./
COPY go.sum ./
RUN go mod download

COPY . .

RUN go test ./...
# Blacksmith's checkout keeps git objects outside the build context, so Go can't read the commit.
RUN CGO_ENABLED=0 go build -buildvcs=false -o /simplerick

## Deploy
FROM gcr.io/distroless/static-debian12

COPY --from=build /simplerick /simplerick

EXPOSE 3000

ENTRYPOINT ["/simplerick"]