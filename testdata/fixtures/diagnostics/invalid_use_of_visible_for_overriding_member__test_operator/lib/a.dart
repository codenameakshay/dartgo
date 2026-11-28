import 'package:meta/meta.dart';

class A {
  @visibleForOverriding
  operator >(A other) => true;
}
