void foo() {
  var _ = [g()];
}

Future<int> g() async => 0;
