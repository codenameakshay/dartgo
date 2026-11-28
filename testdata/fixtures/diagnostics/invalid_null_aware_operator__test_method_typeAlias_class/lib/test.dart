class A {
  static void foo() {}
}

typedef B = A; 

f() {
  B?.foo();
}
