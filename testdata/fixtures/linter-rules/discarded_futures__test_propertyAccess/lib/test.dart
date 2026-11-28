void foo() {
  g().runtimeType;
}

Future<int> g() async => 0;
