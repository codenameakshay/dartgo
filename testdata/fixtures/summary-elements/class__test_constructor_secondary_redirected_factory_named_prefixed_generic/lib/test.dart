import 'foo.dart' as foo;

class C<T, U> {
  factory C() = foo.D<U, T>.named;
  C._();
}
