import 'package:meta/meta.dart';

@doNotStore
String get _v => '';

String get v {
  return _v;
}

String get v2 => _v;

@doNotStore
String get v3 => _v;
