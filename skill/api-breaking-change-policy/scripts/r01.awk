# r01.awk - SK090-R01: a removed field, endpoint or enum value is a breaking change.
# Reads Markdown bullets (- kind | target) or JSON text with a "kind" key. Exit 1 on findings.
BEGIN { found = 0; fence = 0 }
/^[ \t]*```/ { fence = !fence; next }
fence { next }
{
  if ($0 ~ /^[ \t]*[-*][ \t]+remove_(field|endpoint|enum_value)[ \t]*\|/ || $0 ~ /"kind"[ \t]*:[ \t]*"remove_(field|endpoint|enum_value)"/) {
    print file ":" NR ": SK090-R01 removal is a breaking change: add a new version or a deprecation period"
    found = 1
  }
}
END {
  if (fence) {
    print "r01.awk: unclosed code fence" > "/dev/stderr"
    exit 2
  }
  exit found
}
