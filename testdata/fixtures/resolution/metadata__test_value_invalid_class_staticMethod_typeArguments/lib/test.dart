class A {
  static void foo<T>() {}
}

@A.foo<int>
void f() {}
