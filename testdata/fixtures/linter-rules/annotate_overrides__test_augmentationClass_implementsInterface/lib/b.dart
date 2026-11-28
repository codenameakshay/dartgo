part of 'a.dart';

augment abstract interface class C implements HasLength {
  @override
  augment int get length => 42;
}
