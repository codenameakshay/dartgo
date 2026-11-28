abstract class A {}
typedef B = A;
void f() {
  new B();
}
