import 'package:meta/meta.dart';

@immutable
class A {
  const A();
}

class B extends A {
  final String key;
  const B(this.key);
  @override
  operator ==(other) => other is B && other.key == key;
  @override
  int get hashCode => key.hashCode;
}
