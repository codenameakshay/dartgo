void foo() {
  ({Future<int> f,}) _ = (f: g(),);
}

Future<int> g() async => 0;
