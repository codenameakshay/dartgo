abstract class A implements Iterable<int> {
  void f() {
    for (var (a) in super) {}
  }
}
