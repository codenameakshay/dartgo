abstract class A implements Iterable<int> {
  void f() {
    for (var v in super) {}
  }
}
