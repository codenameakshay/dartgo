class A<T> {
  const A();
}

@A<int, String>()
void f() {}
