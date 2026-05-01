# Changelog

All notable changes to the Report Generator Service will be documented in this file.

## [1.0.0] - 2024-05-15

### Added
- Initial release of Report Generator Service
- PDF report generation using ReportLab
  - Professional A4 layout
  - Custom styles for title, sections, body text, code blocks
  - Color-coded severity and priority indicators
  - Multi-section report structure
  - Chinese font support (Noto CJK)
- HTML report generation using Jinja2
  - Responsive design with gradient background
  - 96pt large score display
  - ECharts integration for interactive charts
    - Performance radar chart
    - Issue distribution pie chart
  - Custom Jinja2 filters
    - Markdown to HTML conversion
    - Code syntax highlighting
    - Number and datetime formatting
  - Print-friendly CSS
- Command-line interface
  - Support for PDF, HTML, or both formats
  - Configurable input/output paths
  - Template selection support
- Docker containerization
  - Python 3.11-slim base image
  - wkhtmltopdf for PDF conversion
  - CJK font support
- Kubernetes deployment manifests
  - ConfigMap for configuration
  - PVC for report storage
  - Deployment with 2 replicas
  - Service for internal access
  - CronJob for cleanup
  - RBAC configuration
- Example data files
  - GPU benchmark sample
  - CPU benchmark sample
- Comprehensive documentation
  - README with usage examples
  - Build script with auto-testing
  - Integration guide for Argo Workflows
- Argo Workflows integration
  - Updated complete-benchmark-loop workflow
  - Artifact passing mechanism
  - Optional PDF/HTML output

### Technical Details
- **Python Version**: 3.11+
- **Dependencies**:
  - jinja2>=3.1.0 (HTML templating)
  - markdown>=3.5.0 (Markdown rendering)
  - pygments>=2.17.0 (Code highlighting)
  - reportlab>=4.0.0 (PDF generation)
  - matplotlib>=3.8.0 (Chart generation)
  - pdfkit>=1.0.0 (PDF conversion)
  - pillow>=10.0.0 (Image processing)

### Statistics
- **Total Lines of Code**: ~2000
- **Python Source Files**: 4
- **HTML Templates**: 1 (551 lines)
- **Configuration Files**: 3
- **Documentation**: 350+ lines
- **Example Files**: 2

### Performance
- Report generation time: <10 seconds
- PDF file size: <5MB
- HTML file size: <1MB
- Container memory usage: <2GB

### Known Limitations
- No unit tests yet
- Only default template available (minimal and detailed templates planned)
- Limited chart types (only radar and pie charts)
- Single language support (Chinese/English mixed)

### Future Enhancements
- [ ] Add unit tests
- [ ] Add minimal and detailed templates
- [ ] Support more chart types (line, bar, heatmap)
- [ ] Add theme system (light/dark)
- [ ] Add i18n support
- [ ] Add PDF bookmarks (table of contents)
- [ ] Optimize Docker image size
- [ ] Add structured logging
- [ ] Add real-time report generation via WebSocket
- [ ] Add web-based report preview

## [Unreleased]

### Planned for v1.1.0
- Unit tests with 80%+ coverage
- Minimal report template
- Detailed report template
- Line chart support
- Bar chart support

### Planned for v1.2.0
- Theme system
- Internationalization (i18n)
- PDF bookmarks
- Report caching

### Planned for v2.0.0
- Real-time report generation
- Web-based report viewer
- Custom branding support
- Report template marketplace
