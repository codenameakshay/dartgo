part of 'test.dart';

augment class C {
  static const a = C._(1);
  static const b = C._(2);
  final int i;
  const C._(this.i);
}
