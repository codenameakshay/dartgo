class A {
  A(int x, {int? y});
}
class B extends A {
  B(int z, {int? y}) : super(z, y: y) {
    print(z);
  }
}
