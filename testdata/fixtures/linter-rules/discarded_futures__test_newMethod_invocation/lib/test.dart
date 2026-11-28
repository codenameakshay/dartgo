void foo() {
  g().then((_) {});
}

Future<int> g() async => 0;
