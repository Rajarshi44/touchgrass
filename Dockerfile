# touchgrass in a container: finding, scoring, writing and tracking, with PDFs.
# Run it with the port published to this computer only:
#   docker build -t touchgrass .
#   docker run -p 127.0.0.1:7777:7777 -v touchgrass:/data touchgrass
FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /touchgrass ./cmd/touchgrass

FROM alpine:3
RUN apk add --no-cache ca-certificates chromium font-noto tzdata \
 && adduser -D -u 1000 app && mkdir /data && chown app /data
COPY --from=build /touchgrass /usr/local/bin/touchgrass
# Chromium's own sandbox needs rights a container does not have; the container is the sandbox.
RUN printf '#!/bin/sh\nexec "$(command -v chromium-browser || command -v chromium)" --no-sandbox --disable-dev-shm-usage "$@"\n' > /usr/local/bin/touchgrass-browser \
 && printf '#!/bin/sh\n[ -f /data/touchgrass.yml ] || touchgrass init /data || exit 1\nexec touchgrass "$@"\n' > /usr/local/bin/start \
 && chmod +x /usr/local/bin/touchgrass-browser /usr/local/bin/start
ENV TOUCHGRASS_HOME=/data TOUCHGRASS_IN_CONTAINER=1 TOUCHGRASS_BROWSER=/usr/local/bin/touchgrass-browser
USER app
VOLUME /data
EXPOSE 7777
ENTRYPOINT ["start"]
CMD ["ui", "--no-open"]
