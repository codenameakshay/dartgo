void foo() {
  var _ = {
    'a': g(),
    'b': null,
  };
}

Future<int> g() async => 0;
