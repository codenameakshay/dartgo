abstract class A {
  int Function() f();
}
test(A? a) => a?.f()();
