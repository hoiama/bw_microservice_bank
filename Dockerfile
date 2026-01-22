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
RUN go build -o bw_microservice_bank ./main

# Step 2: run mircoservice
FROM alpine
WORKDIR /app
COPY --from=distro_builder /app/bw_microservice_bank .
EXPOSE 8070
ENTRYPOINT ["./bw_microservice_bank"]
