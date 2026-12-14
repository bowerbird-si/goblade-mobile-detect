# Getting started

Install goblade-mobile-detect, attach the standalone engine option and pass a request's detector through the context of a render.

## Install

Use Go 1.27 or later in your application module.

```sh
go get github.com/bowerbird-si/goblade-mobile-detect
```

## Render a first template

```go
package main

import (
	"context"
	"fmt"

	"github.com/bowerbird-si/goblade"
	"github.com/bowerbird-si/goblade-mobile-detect"
)

func main() {
	engine := goblade.New(mobiledetect.Option())
	detector := mobiledetect.FromUserAgent("Mozilla/5.0 (iPhone) Mobile Safari/604.1")
	ctx := mobiledetect.WithDetector(context.Background(), detector)
	out, err := engine.RenderString(
		"@mobile Phone @elsemobile Other @endmobile",
		nil, goblade.WithContext(ctx),
	)
	if err != nil {
		panic(err)
	}
	fmt.Println(out)
}
```

For HTTP code, use `mobiledetect.FromRequest(r)` to read the User-Agent and
fallback headers together. Bind its result to `r.Context()` and reuse the engine
across requests. In Laravel for Go, [register the package](laravel.md) to let
middleware bind the detector.

See the [directive table](directives.md) for all branches and [Detection](detection.md)
for standalone Go calls.
