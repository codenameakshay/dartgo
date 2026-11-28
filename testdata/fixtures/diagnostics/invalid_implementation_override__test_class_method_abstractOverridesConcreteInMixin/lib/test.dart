mixin M {
  int add(int a, int b) => a + b;
}
class A with M {
  int add();
}
