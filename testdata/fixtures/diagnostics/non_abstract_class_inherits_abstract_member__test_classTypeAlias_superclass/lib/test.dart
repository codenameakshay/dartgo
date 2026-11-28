//@dart=2.19
class M {}
abstract class A {
  m();
}
abstract class B = A with M;
