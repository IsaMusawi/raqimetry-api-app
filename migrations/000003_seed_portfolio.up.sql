-- Seed Profile dari 01. cv_muhammad_isa_almusawi_ats.pdf
INSERT INTO app.profile (id, full_name, headline, location, email, phone, linkedin_url, summary)
VALUES (
    '10000000-0000-0000-0000-000000000001',
    'Muhammad Isa Almusawi',
    'Backend Engineer | Distributed Systems | Geospatial Data Processing',
    'Jakarta, Indonesia',
    'm.isa.almusawi@gmail.com',
    '+62 87840098909',
    'https://www.linkedin.com/in/muhammad-isa-a-590092189/',
    'Backend Engineer with 4+ years building enterprise-grade distributed systems using Go, Java, Python, NoSQL, and SQL - including cross-PDB orchestration, concurrent workflow design, and production observability. Brings 6+ years of prior geodetic engineering experience, providing a rare foundation for designing spatially-aware, data-intensive architectures. Currently expanding into AI backend engineering with hands-on experience building ONNX inference pipelines and hybrid Go/Python microservices for geospatial AI workloads.'
) ON CONFLICT (id) DO NOTHING;

-- Seed Categories & Tags Blog
INSERT INTO app.categories (id, name, slug, description) VALUES
    ('20000000-0000-0000-0000-000000000001', 'Backend Engineering', 'backend-engineering', 'Arsitektur sistem terdistribusi, Go, microservices, dan observability.'),
    ('20000000-0000-0000-0000-000000000002', 'Geospatial & AI', 'geospatial-ai', 'Pengolahan citra satelit, GIS, ONNX runtime, dan hybrid Go/Python pipeline.')
ON CONFLICT (id) DO NOTHING;

INSERT INTO app.tags (id, name, slug) VALUES
    ('30000000-0000-0000-0000-000000000001', 'Go', 'go'),
    ('30000000-0000-0000-0000-000000000002', 'Microservices', 'microservices'),
    ('30000000-0000-0000-0000-000000000003', 'Geospatial', 'geospatial'),
    ('30000000-0000-0000-0000-000000000004', 'ONNX', 'onnx')
ON CONFLICT (id) DO NOTHING;

-- Seed 6 Portofolio dari 02. Portofolio.pdf
INSERT INTO app.portfolios (id, title, slug, role, project_type, tech_stack, repo_url, summary, sort_order, is_published) VALUES
(
    '40000000-0000-0000-0000-000000000001',
    'E-Procurement Platform',
    'e-procurement-platform',
    'Senior Application Development Specialist',
    'enterprise',
    ARRAY['Go','Python','Angular','Oracle SQL','Java Spring Framework','Apache Airflow','Elastic APM'],
    'https://github.com/IsaMusawi/procurement-platform-architecture',
    'A distributed enterprise procurement platform architected as domain-isolated microservices supporting RFI, PR, PO, and cross-domain dashboards with RBAC across 9+ repositories and 6 Oracle PDBs.',
    1, true
),
(
    '40000000-0000-0000-0000-000000000002',
    'Satellite Imagery Cloud Masking Pipeline',
    'satellite-imagery-cloud-masking-pipeline',
    'AI & Backend Engineer',
    'personal_mvp',
    ARRAY['Go','Fiber/Gin','Python','ONNX','OpenCV','MinIO','Docker'],
    'https://github.com/IsaMusawi/sat-vis',
    'A distributed system for processing high-resolution satellite imagery to detect and mask cloud cover using deep learning models and hybrid Go/Python microservices.',
    2, true
),
(
    '40000000-0000-0000-0000-000000000003',
    'Coordinate Conversion Tool',
    'coordinate-conversion-tool',
    'Geodetic Engineer',
    'desktop_tool',
    ARRAY['Python','PyProj','Tkinter','CSV'],
    'https://github.com/IsaMusawi/GUI Transformation coordinate',
    'A desktop application for converting local coordinates to UTM and vice versa with CSV drag-and-drop and automatic UTM zone validation (< 1 second per 1,000 points).',
    3, true
),
(
    '40000000-0000-0000-0000-000000000004',
    'Master Supplier',
    'master-supplier',
    'Application Development Specialist',
    'enterprise',
    ARRAY['Java Spring Framework','ZKoss','Oracle SQL'],
    '',
    'A vendor management and payment integration system with RBAC for admin, finance, and procurement users including vendor CRUD, approval workflows, and historical data tracking.',
    4, true
),
(
    '40000000-0000-0000-0000-000000000005',
    'RIDERS (Review & Individual Development System)',
    'riders',
    'Fullstack Developer',
    'enterprise',
    ARRAY['Java Spring Boot','Angular','Oracle SQL'],
    '',
    'A performance evaluation and employee mentoring system with RBAC, dynamic evaluation parameters without redeploy, and PDF/Excel report export.',
    5, true
),
(
    '40000000-0000-0000-0000-000000000006',
    'GASS (General Affairs Support System)',
    'gass',
    'Application Development Specialist',
    'enterprise',
    ARRAY['Java Spring Framework','ZKoss','Oracle SQL'],
    '',
    'An enterprise asset management system with multi-level PR approvals, vehicle/building inventory, maintenance scheduling, and procurement integration reducing processing time by 3-5 days.',
    6, true
)
ON CONFLICT (id) DO NOTHING;

-- Seed Sections untuk detail kontribusi tiap proyek
INSERT INTO app.portfolio_sections (id, portfolio_id, heading, body, sort_order) VALUES
(
    '50000000-0000-0000-0000-000000000001',
    '40000000-0000-0000-0000-000000000001',
    'Key Engineering Contributions',
    '- Contributed across 9+ repositories covering domain-isolated Go backend services and Angular frontends (RFI, PR, PO, Dashboard, General), each backed by a dedicated Oracle PDB.
- Engineered the cross-PDB Dashboard aggregation service (todo-api) holding concurrent connections to all 6 PDBs with dynamic filters, tabs, and pagination.
- Designed Apache Airflow DAGs for incremental inter-PDB data distribution using a watermark strategy.
- Integrated Elastic APM across all Go services for distributed transaction tracing and SQL span capture per PDB.
- Implemented caching mechanisms invalidated by Airflow DAG completion and enforced unified RBAC across all 5 Angular frontends.',
    1
),
(
    '50000000-0000-0000-0000-000000000002',
    '40000000-0000-0000-0000-000000000002',
    'Key Engineering Contributions',
    '- Hybrid Microservices Architecture: Go-based API for high-performance image tiling coupled with Python workers for heavy AI inference.
- AI Model Integration: ONNX runtime pipeline serving custom segmentation models with minimal overhead.
- Low-Level Data Optimization: Solved memory stride and padding issues during image fragmentation between Go byte slices and Python NumPy arrays.
- False Positive Reduction: Post-processing logic layer filtering varying cloud albedo values.
- Storage Strategy: Integrated MinIO object storage to decouple image persistence from processing logic.',
    1
),
(
    '50000000-0000-0000-0000-000000000003',
    '40000000-0000-0000-0000-000000000003',
    'Key Features',
    '- Coordinate conversion algorithm built with pyproj supporting local to UTM and inverse transforms.
- Desktop UI built with Tkinter including CSV drag-and-drop file upload.
- Batch processing optimized to < 1 second per 1,000 points with automatic UTM zone validation.',
    1
)
ON CONFLICT (id) DO NOTHING;