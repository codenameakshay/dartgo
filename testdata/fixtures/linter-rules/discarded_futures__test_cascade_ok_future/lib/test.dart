void foo() {
  Future<int> _ = g()..hashCode;
}

Future<int> g() async => 0;
