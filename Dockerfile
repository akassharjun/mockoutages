# Builds the mockoutages program for the computer that runs start.sh, so Go does not have to be installed.
FROM golang:1.26-alpine@sha256:4d2cf55d41880773be5cf6ad35fbdd53d3555d44e476a7892594482eac973bbe AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG GOOS GOARCH
RUN CGO_ENABLED=0 GOOS=$GOOS GOARCH=$GOARCH go build -trimpath -ldflags="-s -w" -o /mockoutages ./cmd/mockoutages

FROM scratch
COPY --from=build /mockoutages /mockoutages
