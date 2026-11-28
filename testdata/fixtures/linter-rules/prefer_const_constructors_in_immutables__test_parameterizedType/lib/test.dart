import 'package:meta/meta.dart';

class A<T> {}

@immutable
class C<U> extends A<U> {
  C();
}
