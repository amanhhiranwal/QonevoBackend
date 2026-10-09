import os
from reportlab.lib.pagesizes import letter
from reportlab.lib import colors
from reportlab.lib.units import inch
from reportlab.platypus import SimpleDocTemplate, Paragraph, Spacer, Table, TableStyle, HRFlowable, KeepTogether
from reportlab.lib.styles import getSampleStyleSheet, ParagraphStyle

def build_pdf(filename):
    doc = SimpleDocTemplate(
        filename,
        pagesize=letter,
        rightMargin=0.5*inch,
        leftMargin=0.5*inch,
        topMargin=0.5*inch,
        bottomMargin=0.5*inch
    )

    styles = getSampleStyleSheet()

    # Custom styles
    title_style = ParagraphStyle(
        'DocTitle',
        parent=styles['Title'],
        fontName='Helvetica-Bold',
        fontSize=24,
        leading=28,
        textColor=colors.HexColor('#0f172a'),
        alignment=0,
        spaceAfter=6
    )

    subtitle_style = ParagraphStyle(
        'DocSubTitle',
        parent=styles['Normal'],
        fontName='Helvetica',
        fontSize=12,
        leading=16,
        textColor=colors.HexColor('#64748b'),
        spaceAfter=15
    )

    h2_style = ParagraphStyle(
        'Heading2Custom',
        parent=styles['Heading2'],
        fontName='Helvetica-Bold',
        fontSize=15,
        leading=18,
        textColor=colors.HexColor('#4f46e5'),
        spaceBefore=14,
        spaceAfter=8
    )

    body_style = ParagraphStyle(
        'BodyCustom',
        parent=styles['Normal'],
        fontName='Helvetica',
        fontSize=10,
        leading=14,
        textColor=colors.HexColor('#334155'),
        spaceAfter=6
    )

    code_box_style = ParagraphStyle(
        'CodeBox',
        parent=styles['Normal'],
        fontName='Courier',
        fontSize=9.5,
        leading=13,
        textColor=colors.HexColor('#0f172a'),
        backColor=colors.HexColor('#f8fafc'),
        borderColor=colors.HexColor('#e2e8f0'),
        borderWidth=1,
        borderPadding=8,
        spaceAfter=8,
        borderRadius=6
    )

    story = []

    # Title & Header
    story.append(Paragraph("Qonevo REST API Documentation", title_style))
    story.append(Paragraph("Complete reference guide for consuming product catalogue & inquiry APIs from external websites", subtitle_style))
    story.append(HRFlowable(width="100%", thickness=1.5, color=colors.HexColor('#e2e8f0'), spaceAfter=15))

    # Base URL Pattern
    story.append(Paragraph("Base API URL Pattern", h2_style))
    story.append(Paragraph("All product queries use a single unified REST endpoint supporting <b>type</b> and <b>limit</b> parameters:", body_style))
    story.append(Paragraph("<b>http://localhost:8080/api/v1/products?type={PRODUCT_TYPE}&amp;limit={LIMIT}</b>", code_box_style))

    # Supported Parameters Table
    param_data = [
        [Paragraph("<b>Parameter</b>", body_style), Paragraph("<b>Type</b>", body_style), Paragraph("<b>Supported Values</b>", body_style), Paragraph("<b>Description</b>", body_style)],
        [Paragraph("<b>type</b>", body_style), Paragraph("String", body_style), Paragraph("<b>IFP</b>, <b>CAMERA</b>, <b>INDOOR_LED</b>, <b>OUTDOOR_LED</b>", body_style), Paragraph("Filters products by category.", body_style)],
        [Paragraph("<b>limit</b>", body_style), Paragraph("Integer", body_style), Paragraph("e.g., <b>5</b>, <b>10</b>, <b>20</b>", body_style), Paragraph("Limits number of returned items.", body_style)]
    ]

    param_table = Table(param_data, colWidths=[1.1*inch, 0.8*inch, 2.8*inch, 2.3*inch])
    param_table.setStyle(TableStyle([
        ('BACKGROUND', (0,0), (-1,0), colors.HexColor('#f1f5f9')),
        ('TEXTCOLOR', (0,0), (-1,0), colors.HexColor('#0f172a')),
        ('BOTTOMPADDING', (0,0), (-1,-1), 6),
        ('TOPPADDING', (0,0), (-1,-1), 6),
        ('GRID', (0,0), (-1,-1), 0.5, colors.HexColor('#cbd5e1')),
    ]))
    story.append(param_table)
    story.append(Spacer(1, 15))

    # Endpoints List
    story.append(Paragraph("1. Interactive Flat Panels (IFP)", h2_style))
    story.append(Paragraph("Fetch 5 IFP Displays:", body_style))
    story.append(Paragraph("GET http://localhost:8080/api/v1/products?type=IFP&amp;limit=5", code_box_style))
    story.append(Paragraph("Fetch All IFP Displays:", body_style))
    story.append(Paragraph("GET http://localhost:8080/api/v1/products?type=IFP", code_box_style))

    story.append(Paragraph("2. Cameras", h2_style))
    story.append(Paragraph("Fetch 5 Cameras:", body_style))
    story.append(Paragraph("GET http://localhost:8080/api/v1/products?type=CAMERA&amp;limit=5", code_box_style))
    story.append(Paragraph("Fetch All Cameras:", body_style))
    story.append(Paragraph("GET http://localhost:8080/api/v1/products?type=CAMERA", code_box_style))

    story.append(Paragraph("3. Indoor LED Panels", h2_style))
    story.append(Paragraph("Fetch 5 Indoor LED Panels:", body_style))
    story.append(Paragraph("GET http://localhost:8080/api/v1/products?type=INDOOR_LED&amp;limit=5", code_box_style))
    story.append(Paragraph("Fetch All Indoor LED Panels:", body_style))
    story.append(Paragraph("GET http://localhost:8080/api/v1/products?type=INDOOR_LED", code_box_style))

    story.append(Paragraph("4. Outdoor LED Panels", h2_style))
    story.append(Paragraph("Fetch 5 Outdoor LED Panels:", body_style))
    story.append(Paragraph("GET http://localhost:8080/api/v1/products?type=OUTDOOR_LED&amp;limit=5", code_box_style))
    story.append(Paragraph("Fetch All Outdoor LED Panels:", body_style))
    story.append(Paragraph("GET http://localhost:8080/api/v1/products?type=OUTDOOR_LED", code_box_style))

    story.append(Paragraph("5. General / All Catalogue Items", h2_style))
    story.append(Paragraph("Fetch 10 Products Across All Categories:", body_style))
    story.append(Paragraph("GET http://localhost:8080/api/v1/products?limit=10", code_box_style))
    story.append(Paragraph("Fetch Entire Catalogue (No Filter):", body_style))
    story.append(Paragraph("GET http://localhost:8080/api/v1/products", code_box_style))

    story.append(Spacer(1, 10))
    story.append(HRFlowable(width="100%", thickness=1, color=colors.HexColor('#e2e8f0'), spaceAfter=10))

    # Additional API Endpoints
    story.append(Paragraph("6. Public Contact Submission API", h2_style))
    story.append(Paragraph("Submit inquiry form submissions from an external website:", body_style))
    story.append(Paragraph("POST http://localhost:8080/api/v1/contact/create-contact", code_box_style))
    story.append(Paragraph("<b>Payload Example:</b>", body_style))
    json_sample = """{
  "fullName": "Jane Doe",
  "email": "jane@example.com",
  "countryCode": "+61",
  "phoneNumber": "1234567890",
  "companyName": "Acme Corp",
  "websiteUrl": "https://example.com",
  "helpMessage": "Inquiry regarding Outdoor LED panels"
}"""
    story.append(Paragraph(json_sample.replace('\n', '<br/>').replace(' ', '&nbsp;'), code_box_style))

    doc.build(story)
    print("PDF generated successfully:", filename)

if __name__ == "__main__":
    pdf_path = "/Users/amanhiranwal/Desktop/Projects/Static/Qonevo/qonevo-backend/Qonevo_API_Documentation.pdf"
    build_pdf(pdf_path)
