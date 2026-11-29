import 'dart:io';

import 'package:dartgo_oracle/extract/mock_flutter.dart';
import 'package:path/path.dart' as p;

// Run with an SDK checkout and a fresh output directory.
void main(List<String> args) {
  final [sdk, destination] = args;
  if (Directory(destination).existsSync()) {
    throw ArgumentError('Expected a fresh output directory');
  }
  vendorMockFlutter(sdk, destination);

  // These mock declarations are not included in MockPackagesMixin.addFlutter.
  for (final path in [
    'lib/src/cupertino/theme.dart',
    'lib/src/material/color_scheme.dart',
    'lib/src/material/theme_data.dart',
    'lib/src/widgets/app.dart',
  ]) {
    if (File(p.join(destination, path)).existsSync()) {
      throw StateError('Exported an unused SDK mock declaration: $path');
    }
  }
  if (!File(p.join(destination, 'lib/src/widgets/basic.dart')).existsSync()) {
    throw StateError('Missing an included SDK mock declaration');
  }
}
