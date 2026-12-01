class A {
  factory A() => throw 0;
}

@A
void f() {}
