class A {
  const A(int i) : assert(i == 1);
}
mixin M {}
class B = A with M;
const b = B(2);
