FROM golang:1.25-alpine

WORKDIR /app

CMD ["tail", "-f", "/dev/null"]