# Directives

The eight conditional families from PHP select what GoBlade renders. Go templates can also check an explicit Mobile Detect rule key.

| Opening | Alternate | Closing | First branch |
| --- | --- | --- | --- |
| `@desktop` | `@elsedesktop` | `@enddesktop` | `IsMobile()` is false |
| `@handheld` | `@elsehandheld` | `@endhandheld` | `IsMobile()` is true, including tablets |
| `@tablet` | `@elsetablet` | `@endtablet` | `IsTablet()` is true |
| `@nottablet` | `@elsenottablet` | `@endnottablet` | `IsTablet()` is false |
| `@mobile` | `@elsemobile` | `@endmobile` | Mobile device with no tablet match |
| `@notmobile` | `@elsenotmobile` | `@endnotmobile` | Tablet or non-mobile device |
| `@android` | `@elseandroid` | `@endandroid` | Always false, as in PHP |
| `@ios` | `@elseios` | `@endios` | The `iOS` rule matches |

An alternate tag is an unconditional `@else`. Generic `@else` and
`@elseif(expression)` also work in these blocks. The GoBlade parser reads the
resulting conditional, so any of the closing tags above can close the block.
Balanced arguments on the upstream tags are discarded. Keep a space or
punctuation between a word and a tag.

`@android` checks the upstream key `Android`, which has no rule in Mobile
Detect 2.8.47. For Android detection, use `@os("AndroidOS")`.

## Rule-key checks

`@browser(key)`, `@os(key)` and `@device(key)` are Go extensions. Each checks
`Is(key)` against the same rule keys. The key can be a string literal or a
GoBlade expression that returns a string. Their alternate and closing tags
follow the same pattern as the upstream tags.

```blade
@os("AndroidOS")
    <a href="/download/android">Get the Android app</a>
@elseos
    <a href="/download">Choose a download</a>
@endos
```

| Template helper | Result |
| --- | --- |
| `mobile_detect.is_mobile()` | Mobile, including tablets |
| `mobile_detect.is_tablet()` | Tablet |
| `mobile_detect.is("iPhone")` | Rule key matches the prepared User-Agent |

Reserve the `mobile_detect` binding for these functions. They read the
detector from the current render context.
