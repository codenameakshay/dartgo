void f(A x) {
  if (x case R _) {}
}

final class A {}
final class A2 extends A {}
final class A3 implements A {}
class R {}
