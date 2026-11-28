abstract class C<T> {
  T m();
}
class E implements C<E> {
  E m() {
    return this;
  }
}
