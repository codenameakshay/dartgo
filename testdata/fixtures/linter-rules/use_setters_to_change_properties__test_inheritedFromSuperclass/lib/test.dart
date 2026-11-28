abstract class A {
  void setX(int x);
}

class B extends A {
  int x = 0;

  void setX(int x) {
    this.x = x;
  }
}
