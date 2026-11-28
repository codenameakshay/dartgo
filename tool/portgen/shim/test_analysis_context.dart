// A stand-in for the analyzer's test_analysis_context.dart; internal/model has the Go counterpart by hand.
import 'package:analyzer/src/dart/element/element.dart';
import 'package:analyzer/src/dart/element/type_provider.dart';
import 'package:analyzer/src/dart/element/type_system.dart';
import 'package:analyzer/src/dart/analysis/session.dart';
import 'package:analyzer/src/summary2/reference.dart';
import 'package:analyzer_testing/resource_provider_mixin.dart';

class TestAnalysisOptions {
  bool get strictCasts => false;
}

class TestAnalysisContext {
  final RootReference rootReference = RootReference();
  final TestAnalysisOptions analysisOptions = TestAnalysisOptions();
  late final LibraryElementImpl coreLibrary;
  late final LibraryElementImpl asyncLibrary;
  late final AnalysisSessionImpl analysisSession;
  late final TypeProviderImpl typeProvider;
  late final TypeSystemImpl typeSystem;

  TestAnalysisContext(ResourceProviderMixin resources);
}
