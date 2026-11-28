import 'package:meta/meta.dart';

final f = switch (v) {
  '' => 1,
  _ => 2,
};

@doNotStore
String? get v => '';
