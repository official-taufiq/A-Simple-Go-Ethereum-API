FROM debian:stable-slim

RUN apt-get update && \
    apt-get install -y ca-certificates && \
    rm -rf /var/lib/apt/lists/*

COPY Eth-API-in-Go /bin/Eth-API-in-Go

ENV NODE_API_URL="ENTER YOUR OWN NODE_API_URL"

CMD [ "/bin/Eth-API-in-Go" ]