void foo() {
  (Future<int>,) _ = (g(),);
}

Future<int> g() async => 0;
