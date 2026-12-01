import 'package:meta/meta.dart' as meta;

class Foo {
  @meta.UseResult.unless(parameterDefined: 'undef')
  int foo([int? value]) => value ?? 0;
}
