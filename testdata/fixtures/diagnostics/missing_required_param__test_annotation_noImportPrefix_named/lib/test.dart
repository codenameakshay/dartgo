class A {
  const A.named({required int a});
}

@A.named()
void f() {}
