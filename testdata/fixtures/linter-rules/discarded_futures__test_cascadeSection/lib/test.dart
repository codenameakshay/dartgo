void foo() {
  var _ = 0..g();
}

extension on int {
  Future<int> g() async => this;
}
