void f(MyClass i) {
  (switch (i.runtimeType) {
    const (MyClass) => null,
    _ => null,
  });
}

class MyClass {
  @override
  Type get runtimeType => int;
}
