import 'dart:typed_data';

import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import 'package:file_picker/file_picker.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:frontend/services/api_client.dart';
import 'package:dio/dio.dart';

class GeneratorFlowScreen extends ConsumerStatefulWidget {
  const GeneratorFlowScreen({super.key});

  @override
  ConsumerState<GeneratorFlowScreen> createState() =>
      _GeneratorFlowScreenState();
}

class _GeneratorFlowScreenState extends ConsumerState<GeneratorFlowScreen> {
  int _currentStep = 0;
  final _formKey = GlobalKey<FormState>();

  // Controllers for Form
  final _examNameController = TextEditingController(text: "Term Examination");
  final _subjectController = TextEditingController(text: "Mathematics");
  final _countController = TextEditingController(text: "15");
  String _selectedClass = "Class 10";

  final _thresholdController = TextEditingController(
    text:
        "Section A: 10 MCQ (1 Mark each)\nSection B: 5 Short Answer (2 Marks each)",
  );
  final _syllabusController = TextEditingController();

  final List<String> _availableBloomLevels = [
    "Remembering",
    "Understanding",
    "Applying",
    "Analyzing",
    "Evaluating",
    "Creating",
  ];
  final List<String> _selectedBloomLevels = ["Understanding", "Applying"];

  bool isGenerating = false;
  String? _selectedFileName;
  Uint8List? _selectedFileBytes;

  final List<String> _classes = [
    "Class 1",
    "Class 2",
    "Class 3",
    "Class 4",
    "Class 5",
    "Class 6",
    "Class 7",
    "Class 8",
    "Class 9",
    "Class 10",
  ];

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) => _ensureAuthenticated());
  }

  Future<void> _ensureAuthenticated() async {
    final api = ref.read(apiClientProvider);
    if (!await api.hasToken() && mounted) {
      context.go('/login');
    }
  }

  @override
  void dispose() {
    _examNameController.dispose();
    _subjectController.dispose();
    _countController.dispose();
    _thresholdController.dispose();
    _syllabusController.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        leading: BackButton(onPressed: () => context.go('/')),
        title: const Text('Configure Question Paper'),
      ),
      body: Center(
        child: Container(
          constraints: const BoxConstraints(maxWidth: 800),
          child: Stepper(
            type: StepperType.vertical,
            currentStep: _currentStep,
            onStepContinue: () {
              if (_currentStep == 2) {
                _generatePaper();
              } else {
                if (_validateCurrentStep()) {
                  setState(() => _currentStep += 1);
                }
              }
            },
            onStepCancel: () {
              if (_currentStep > 0) {
                setState(() => _currentStep -= 1);
              } else {
                context.go('/');
              }
            },
            controlsBuilder: (context, details) {
              final isLastStep = _currentStep == 2;
              return Padding(
                padding: const EdgeInsets.only(top: 32.0),
                child: Row(
                  children: [
                    FilledButton.icon(
                      onPressed: isGenerating ? null : details.onStepContinue,
                      icon: isGenerating
                          ? const SizedBox(
                              width: 20,
                              height: 20,
                              child: CircularProgressIndicator(
                                color: Colors.white,
                                strokeWidth: 2,
                              ),
                            )
                          : Icon(
                              isLastStep
                                  ? Icons.auto_awesome
                                  : Icons.arrow_forward,
                            ),
                      label: Text(isLastStep ? 'Generate via AI' : 'Continue'),
                    ),
                    const SizedBox(width: 16),
                    if (_currentStep > 0 && !isGenerating)
                      TextButton(
                        onPressed: details.onStepCancel,
                        child: const Text('Back'),
                      ),
                  ],
                ),
              );
            },
            steps: [
              Step(
                title: const Text(
                  'Exam Details',
                  style: TextStyle(fontSize: 18, fontWeight: FontWeight.bold),
                ),
                isActive: _currentStep >= 0,
                content: Form(key: _formKey, child: _buildExamDetailsForm()),
              ),
              Step(
                title: const Text(
                  'Paper Rules',
                  style: TextStyle(fontSize: 18, fontWeight: FontWeight.bold),
                ),
                isActive: _currentStep >= 1,
                content: _buildParametersForm(),
              ),
              Step(
                title: const Text(
                  'Source Content',
                  style: TextStyle(fontSize: 18, fontWeight: FontWeight.bold),
                ),
                isActive: _currentStep >= 2,
                content: _buildSyllabusInput(),
              ),
            ],
          ),
        ),
      ),
    );
  }

  bool _validateCurrentStep() {
    if (_currentStep == 0) {
      return _formKey.currentState?.validate() ?? false;
    }
    if (_currentStep == 1) {
      final count = int.tryParse(_countController.text.trim());
      if (count == null || count < 1 || count > 50) {
        ScaffoldMessenger.of(context).showSnackBar(
          const SnackBar(
            content: Text("Question count must be between 1 and 50"),
          ),
        );
        return false;
      }
      if (_selectedBloomLevels.isEmpty) {
        ScaffoldMessenger.of(context).showSnackBar(
          const SnackBar(content: Text("Select at least one Bloom level")),
        );
        return false;
      }
    }
    return true;
  }

  Widget _buildExamDetailsForm() {
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 16.0),
      child: Column(
        children: [
          TextFormField(
            controller: _examNameController,
            validator: (value) => (value == null || value.trim().isEmpty)
                ? "Exam name is required"
                : null,
            decoration: const InputDecoration(
              labelText: 'Exam Name',
              border: OutlineInputBorder(),
            ),
          ),
          const SizedBox(height: 16),
          Row(
            children: [
              Expanded(
                child: DropdownButtonFormField<String>(
                  initialValue: _selectedClass,
                  decoration: const InputDecoration(
                    labelText: 'Class Level',
                    border: OutlineInputBorder(),
                  ),
                  items: _classes
                      .map(
                        (cls) => DropdownMenuItem(value: cls, child: Text(cls)),
                      )
                      .toList(),
                  onChanged: (v) => setState(() => _selectedClass = v!),
                ),
              ),
              const SizedBox(width: 16),
              Expanded(
                child: TextFormField(
                  controller: _subjectController,
                  validator: (value) => (value == null || value.trim().isEmpty)
                      ? "Subject is required"
                      : null,
                  decoration: const InputDecoration(
                    labelText: 'Target Subject',
                    border: OutlineInputBorder(),
                  ),
                ),
              ),
            ],
          ),
        ],
      ),
    );
  }

  Widget _buildParametersForm() {
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 16.0),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          const Text(
            "Define exact mark distribution and question counts.",
            style: TextStyle(color: Colors.grey),
          ),
          const SizedBox(height: 16),
          TextFormField(
            controller: _countController,
            keyboardType: TextInputType.number,
            decoration: const InputDecoration(
              labelText: 'Maximum Questions',
              border: OutlineInputBorder(),
              helperText: 'The backend enforces this upper bound.',
            ),
          ),
          const SizedBox(height: 16),
          TextFormField(
            controller: _thresholdController,
            maxLines: 4,
            decoration: const InputDecoration(
              labelText: 'Threshold Constraints',
              hintText:
                  "E.g. Section A: 5 MCQ (1 Mark)\nSection B: 2 Essay (5 Marks)",
              border: OutlineInputBorder(),
            ),
          ),
          const SizedBox(height: 16),
          const Text(
            "Bloom's Taxonomy Levels",
            style: TextStyle(fontWeight: FontWeight.bold),
          ),
          const SizedBox(height: 8),
          Wrap(
            spacing: 8.0,
            runSpacing: 4.0,
            children: _availableBloomLevels.map((level) {
              return FilterChip(
                label: Text(level),
                selected: _selectedBloomLevels.contains(level),
                onSelected: (bool selected) {
                  setState(() {
                    if (selected) {
                      _selectedBloomLevels.add(level);
                    } else {
                      _selectedBloomLevels.removeWhere((item) => item == level);
                    }
                  });
                },
              );
            }).toList(),
          ),
        ],
      ),
    );
  }

  Widget _buildSyllabusInput() {
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 16.0),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          const Text(
            "Upload an Excel question bank or type syllabus content directly.",
            style: TextStyle(color: Colors.grey),
          ),
          const SizedBox(height: 16),
          TextFormField(
            controller: _syllabusController,
            maxLines: 4,
            decoration: const InputDecoration(
              hintText: "E.g., Chapters: Geometry, Algebra...",
              border: OutlineInputBorder(),
            ),
          ),
          const SizedBox(height: 16),
          OutlinedButton.icon(
            onPressed: () async {
              FilePickerResult? result = await FilePicker.pickFiles(
                type: FileType.custom,
                allowedExtensions: ['xlsx', 'xls'],
                withData: true,
              );
              if (result != null) {
                setState(() {
                  _selectedFileName = result.files.single.name;
                  _selectedFileBytes = result.files.single.bytes;
                });
              }
            },
            icon: const Icon(Icons.upload_file),
            label: Text(_selectedFileName ?? "Upload Excel Question Bank"),
            style: OutlinedButton.styleFrom(
              padding: const EdgeInsets.symmetric(horizontal: 24, vertical: 16),
            ),
          ),
        ],
      ),
    );
  }

  void _generatePaper() async {
    if (!_validateCurrentStep()) return;
    if (_syllabusController.text.trim().isEmpty && _selectedFileBytes == null) {
      ScaffoldMessenger.of(context).showSnackBar(
        const SnackBar(
          content: Text("Add syllabus text or upload an Excel question bank"),
        ),
      );
      return;
    }
    setState(() => isGenerating = true);

    try {
      final api = ref.read(apiClientProvider);
      String generatedFilePath = "";

      if (_selectedFileBytes != null) {
        FormData formData = FormData.fromMap({
          "file": MultipartFile.fromBytes(
            _selectedFileBytes!,
            filename: _selectedFileName ?? "upload.xlsx",
          ),
        });
        final uploadRes = await api.post('generate/upload', data: formData);
        generatedFilePath = uploadRes.data['file_path'] ?? "";
      }

      final count = int.tryParse(_countController.text.trim()) ?? 10;

      final genPayload = {
        "exam_name": _examNameController.text.trim(),
        "class_level": _selectedClass,
        "subject": _subjectController.text.trim(),
        "thresholds": _thresholdController.text.trim(),
        "syllabus_text": _syllabusController.text.trim(),
        "file_path": generatedFilePath,
        "bloom_levels": _selectedBloomLevels.isEmpty
            ? "Understanding"
            : _selectedBloomLevels.join(", "),
        "difficulty": "Medium",
        "language": "English",
        "type": "Mixed / Custom",
        "count": count,
      };

      final res = await api.post('generate/questions', data: genPayload);
      final paperId = res.data['paper']?['id']?.toString();

      if (mounted) {
        setState(() => isGenerating = false);
        if (paperId == null) {
          throw Exception("Backend did not return a paper id");
        }
        context.go('/editor/$paperId');
      }
    } catch (e) {
      if (mounted) {
        setState(() => isGenerating = false);
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(
            content: Text("Generation Error: $e"),
            backgroundColor: Colors.red,
          ),
        );
      }
    }
  }
}
