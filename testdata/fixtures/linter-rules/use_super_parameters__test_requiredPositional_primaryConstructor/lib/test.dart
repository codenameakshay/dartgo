class B(final int foo, final int bar);
class C(int foo, int bar) extends B {
  this : super(foo, bar);
}
