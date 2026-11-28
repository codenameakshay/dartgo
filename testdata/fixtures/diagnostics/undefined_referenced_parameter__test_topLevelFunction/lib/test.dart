import 'package:meta/meta.dart';

@UseResult.unless(parameterDefined: 'undef')
int foo([int? value]) => value ?? 0;
