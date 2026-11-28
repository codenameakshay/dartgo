import 'lib1.dart' as lib1;

class B {
  final Object? a;
  const B() : a = lib1.A.new;
}
