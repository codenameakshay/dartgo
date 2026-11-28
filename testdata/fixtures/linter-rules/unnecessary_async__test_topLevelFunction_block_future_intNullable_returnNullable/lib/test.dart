Future<int?> f(int? x) async {
  return x == null ? null : Future.value(x);
}
