# Troubleshooting

Find the reason for an unexpected device verdict, an inert Android branch or a tag that GoBlade leaves in the rendered output.

| Symptom | Cause and fix |
| --- | --- |
| Pages always take the desktop branch | Pass the detector using `goblade.WithContext` in a standalone render. In Laravel, install the package or attach its middleware and pass the request context to Blade. |
| A phone still gets desktop content | Inspect the actual request headers and the prepared User-Agent. Proxies can remove the User-Agent or replace it with an unrecognized value. |
| An Android phone takes the `@elseandroid` branch | The upstream tag checks the nonexistent `Android` rule. Use `@os("AndroidOS")`. |
| A tablet takes the `@elsemobile` branch | `@mobile` selects handheld devices with no tablet match. Use `@handheld` to include tablets. |
| A tag appears as literal text | Separate it from the preceding word and register the engine's extension. For a custom precompiler pipeline, include `mobiledetect.Rewrite`. |
| A key check fails to compile | Quote a literal key, as in `@browser("Chrome")`, or supply a string-valued GoBlade variable. |
