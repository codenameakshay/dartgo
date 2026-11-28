void foo() {
  // ignore: unnecessary_cast
  Future<int> _ = g() as Future<int>;
}

Future<int> g() async => 0;
