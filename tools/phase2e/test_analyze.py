import unittest

from analyze import finish_stat, new_stat, single_added_key


class AttributionTest(unittest.TestCase):
    def test_single_addition(self):
        self.assertEqual(single_added_key({}, {"a": False}), "a")
        self.assertEqual(single_added_key({"a": True}, {"b": False, "a": True}), "b")
        self.assertIsNone(single_added_key({"a": True}, {"a": False, "b": False}))
        self.assertIsNone(single_added_key({"a": True}, {"a": 1, "b": False}))
        self.assertIsNone(single_added_key({}, {"a": True, "b": False}))
        self.assertIsNone(single_added_key({"a": True}, {"b": True}))

    def test_unknown_source(self):
        row = finish_stat("example", new_stat())
        for field in ("external_business_state", "determinable_from_message", "caller_must_supply"):
            self.assertEqual(row[field], "unknown")


if __name__ == "__main__":
    unittest.main()
