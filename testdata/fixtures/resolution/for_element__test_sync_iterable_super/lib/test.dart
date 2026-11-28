abstract class A implements Iterable<int> {
  void f(v) {
    [for (v in super) 0];
  }
}
