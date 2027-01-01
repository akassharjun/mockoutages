# Builds the mockoutages program for the computer that runs start.sh, so Go does not have to be installed.
FROM golang:1.27-alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG GOOS GOARCH
RUN CGO_ENABLED=0 GOOS=$GOOS GOARCH=$GOARCH go build -trimpath -ldflags="-s -w" -o /mockoutages ./cmd/mockoutages

FROM scratch
COPY --from=build /mockoutages /mockoutages
