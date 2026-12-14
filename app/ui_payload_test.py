import unittest
from pathlib import Path
from ui_payload import check_payload, encoded_size, MAX_ENCODED_BYTES, NATIVE_RESERVE
class PayloadTests(unittest.TestCase):
    def test_exact_document_plus_native_bridge(self):
        root=Path(__file__).parent
        self.assertLess(check_payload((root/'ui.html').read_text(),(root/'native_bridge.js').read_text())+NATIVE_RESERVE,MAX_ENCODED_BYTES)
    def test_encoded_size_not_raw_utf8(self):
        self.assertGreater(encoded_size("<"*700000),2*1024*1024)
        with self.assertRaises(ValueError):check_payload("<"*700000,"")
    def test_bridge_included_in_budget(self):
        with self.assertRaises(ValueError):check_payload("/*__NATIVE_BOOTSTRAP__*/","<"*700000)
if __name__=='__main__':unittest.main()
