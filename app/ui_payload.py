"""Conservative budget for WebView2 NavigateToString, including the native bridge."""
from urllib.parse import quote
MAX_ENCODED_BYTES = 1900000
NATIVE_RESERVE = 65536
def encoded_size(html):
    return len("data:text/html;charset=utf-8," + quote(html, safe="~()*!.'-"))
def check_payload(html, bridge):
    # The per-launch secret replaces the empty marker with a 64-digit token.
    bridge = bridge.replace('/*__SESSION_TOKEN__*/""', '"' + '0'*64 + '"')
    loaded = html.replace('/*__NATIVE_BOOTSTRAP__*/', bridge, 1)
    size = encoded_size(loaded)
    if size + NATIVE_RESERVE > MAX_ENCODED_BYTES:
        raise ValueError(f"Embedded UI exceeds the safe WebView2 navigation budget: {size:,} encoded bytes plus reserve")
    return size
