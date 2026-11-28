void foo() {
  var _ = 1 == 1 ? g() : Future.value(1);
}

Future<int> g() async => 0;
