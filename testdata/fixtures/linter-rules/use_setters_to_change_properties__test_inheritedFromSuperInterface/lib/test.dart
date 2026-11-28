abstract class A {
  void setX(int x);
}

class B implements A {
  int x = 0;

  void setX(int x) {
    this.x = x;
  }
}
