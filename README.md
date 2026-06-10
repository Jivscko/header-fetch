# header-fetch

A tiny, fast Go CLI to inspect HTTP response headers for any URL. Perfect for debugging APIs, verifying CDN behavior, checking security headers, or quickly seeing what a server returns without downloading the body.

## Features

- **Zero dependencies** (standard library only)
- Inspect one or multiple URLs in a single run
- Optional JSON output for piping into other tools
- Optional redirect following
- Configurable request timeout
- Adds `https://` automatically if the scheme is missing

## Installation

### From source

```bash
go install github.com/Jivscko/header-fetch@latest
```

### Build locally

```bash
git clone https://github.com/Jivscko/header-fetch.git
cd header-fetch
go build -o header-fetch main.go
mv header-fetch $GOPATH/bin/   # or any directory in your $PATH
```

## Usage

```bash
# Basic usage
header-fetch example.com

# Multiple URLs
header-fetch https://api.github.com https://httpbin.org/get

# Output as JSON
header-fetch -json example.com

# Follow redirects
header-fetch -follow bit.ly/3xyz123

# Custom timeout
header-fetch -timeout 5s example.com
```

## Example Output

```text
https://example.com
===================
Status: 200 OK
Accept-Ranges: bytes
Cache-Control: max-age=604800
Content-Length: 1256
Content-Type: text/html; charset=UTF-8
Etag: "3147526947+gzip"
Last-Modified: Thu, 17 Oct 2019 07:18:26 GMT
Server: ECS (dcb/7EA2)
```

## License

MIT
