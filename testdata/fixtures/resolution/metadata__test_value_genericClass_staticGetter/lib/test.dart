class A<T> {
  static T get foo {}
}

@A.foo
void f() {}
