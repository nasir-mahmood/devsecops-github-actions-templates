FROM golang:1-alpine AS build
WORKDIR /src
COPY go.mod *.go ./
RUN CGO_ENABLED=0 go build -o /app .

# The final image holds only the program
FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=build /app /app
USER nonroot
EXPOSE 8080
CMD ["/app"]
