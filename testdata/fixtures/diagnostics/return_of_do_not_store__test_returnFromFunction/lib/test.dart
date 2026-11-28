import 'package:meta/meta.dart';

@doNotStore
String get v => '';

String getV() {
  return v;
}

String getV2() => v;

@doNotStore
String getV3() => v;
