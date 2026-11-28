import 'package:meta/meta.dart';

const s = 'undef';

class Foo {
  @UseResult.unless(parameterDefined: s)
  int foo([int? value]) => value ?? 0;
}
