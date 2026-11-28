void f() {
  final l = [];
  [].where((e) => l.contains(e) || e is int);
}
