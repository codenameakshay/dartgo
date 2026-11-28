Future<int> foo<T extends Future<int>>(T v) async {
  try {
    return v;
  } catch (_) {}
  return v;
}
