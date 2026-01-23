# Step 1: Compile the app
FROM golang:1.25-alpine AS distro_builder
WORKDIR /app
ARG GITHUB_TOKEN
ENV GOPRIVATE=github.com/bindways/*
ENV GONOSUMDB=github.com/bindways/*
RUN apk add --no-cache git ca-certificates
RUN git config --global url."https://${GITHUB_TOKEN}:@github.com/".insteadOf "https://github.com/"
COPY ./golang .
RUN go mod download
RUN go build -o binary ./main

# Step 2: run mircoservice
FROM alpine
WORKDIR /app
COPY --from=distro_builder /app/binary .
EXPOSE 8016

ARG DEPLOY
ENV DEPLOY_ENV=${DEPLOY}

ENTRYPOINT ["/bin/sh", "-c", "./binary -host container -deploy ${DEPLOY_ENV}"]
