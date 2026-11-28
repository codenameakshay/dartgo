import 'foo.dart';

class C<T, U> {
  factory C() = D<U, T>;
  C._();
}
