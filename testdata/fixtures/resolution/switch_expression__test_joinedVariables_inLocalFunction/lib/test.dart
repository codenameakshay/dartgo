abstract class C {
  List<int> get values;
}
abstract class D {
  List<int> get values;
}
test(Object o) => () =>
  switch (o) {
    C(:var values) || D(:var values) =>
      [for (var value in values) value + 1],
    _ => []
  };
