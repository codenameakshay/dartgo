Future<int> foo() async {
  try {
    try {
    } catch (_) {
      return Future.value(42);
    }
  } catch (_) {}
  return -1;
}
