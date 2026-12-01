class A {
  const A(Object? o);
}

@A([for (var i in []) i])
void f() {}
