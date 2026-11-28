void foo() {
  var _ = {
    'a': g(),
    'b': '',
  };
}

Future<int> g() async => 0;
