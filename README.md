# ddns-server

Serverless dynamic DNS. It keeps a Route 53 record pointing at a home or office connection whose IP changes, for the cost of a few Lambda calls.

## How it works

1. A client such as `ddclient` calls `GET /refresh-ip` with its login and password.
2. The Lambda reads the caller's IP from `X-Forwarded-For` and the domain from the `hostname` parameter.
3. If the IP in DynamoDB is the same, it stops there.
4. If it changed, it updates the A record in Route 53 and then saves the new IP.

## Stack

Go, AWS Lambda (arm64), API Gateway, DynamoDB, Route 53 and AWS SAM.

## Run it locally

Create a `.env` file with your AWS credentials, `AWS_STACK_NAME`, `HOSTED_ZONE_ID`, `DDNS_USER` and `DDNS_PASSWORD`, then:

```bash
make up
```

The function listens on port 8080 through [lambdarpc](https://github.com/ricardocermeno/lambdarpc), and the Delve debugger on port 4000.

## Deploy

The stack expects a DynamoDB table named `DNS` with `Domain` as its key.

```bash
make sam.build
make deploy.dev
```

## Access

Every call needs the user and password set in `DDNS_USER` and `DDNS_PASSWORD`, sent as Basic auth. Without them the function answers `401 badauth`. Use a random password of 16 characters or more.
