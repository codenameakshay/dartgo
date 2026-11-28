void foo() {
  Future<int> _ = 1 == 1 ? g() : Future.value(1);
}

Future<int> g() async => 0;
