abstract class C<T> {
  T get g;
}
class E implements C<E> {
  @override
  E get g {
    return this;
  }
}
