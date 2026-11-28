class A<T extends num> {
  const A();
}

@A<String>()
void f() {}
