Future<void> foo() async {
  try {
    {
      return Future<Null>.value(null);
    }
  } catch (_) {}
}
