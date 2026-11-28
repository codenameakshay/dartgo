Future<int> foo<T extends Future<int>>(T v) async {
  return v;
}
