package templates

const ResetPasswordEmailTemplate = `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Password Reset - Eureka AI</title>
    <link href="https://fonts.googleapis.com/css2?family=Sora:wght@300;400;600&display=swap" rel="stylesheet">
    <style>
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }

        body {
            font-family: "Sora", -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif;
            line-height: 1.6;
            background: #0e0f14;
            padding: 20px;
        }

        .email-wrapper {
            max-width: 520px;
            margin: 0 auto;
        }

        .email-container {
            background: #16171d;
            border-radius: 16px;
            overflow: hidden;
            box-shadow: 0 10px 40px rgba(0, 0, 0, 0.4);
            border: 1px solid rgba(255, 255, 255, 0.08);
        }

        .email-header {
            padding: 32px 24px;
            text-align: center;
        }

        .logo {
            display: inline-block;
            font-size: 24px;
            font-weight: 600;
            color: #5b7fff;
            margin-bottom: 16px;
            letter-spacing: -0.5px;
        }

        .email-header h1 {
            font-size: 24px;
            font-weight: 600;
            color: #e5e7eb;
            margin-bottom: 8px;
            letter-spacing: -0.3px;
        }

        .email-header p {
            font-size: 14px;
            color: #9ca3af;
            font-weight: 300;
        }

        .email-content {
            padding: 32px 24px;
            color: #d1d5db;
        }

        .email-content p {
            margin-bottom: 16px;
            font-size: 14px;
            line-height: 1.7;
        }

        .email-content strong {
            color: #e5e7eb;
            font-weight: 600;
        }

        .highlight {
            color: #5b7fff;
            font-weight: 500;
        }

        .cta-section {
            margin: 28px 0;
            text-align: center;
        }

        .cta-button {
            display: inline-block;
            background: #5b7fff;
            color: white;
            padding: 12px 32px;
            border-radius: 8px;
            text-decoration: none;
            font-weight: 500;
            font-size: 14px;
            letter-spacing: 0.2px;
            transition: all 0.2s ease;
            border: none;
        }

        .cta-button:hover {
            background: #4a6ae8;
            transform: translateY(-1px);
        }

        .link-copy {
            background: rgba(91, 127, 255, 0.08);
            border: 1px solid rgba(91, 127, 255, 0.15);
            border-radius: 8px;
            padding: 16px;
            margin: 24px 0;
            text-align: center;
        }

        .link-copy p {
            font-size: 12px;
            color: #9ca3af;
            margin-bottom: 8px;
        }

        .link-copy a {
            word-break: break-all;
            color: #5b7fff;
            text-decoration: none;
            font-size: 12px;
            font-weight: 500;
        }

        .divider {
            height: 1px;
            background: rgba(255, 255, 255, 0.08);
            margin: 24px 0;
        }

        .security-note {
            background: rgba(239, 68, 68, 0.08);
            border-left: 3px solid #ef4444;
            padding: 12px 16px;
            margin: 20px 0;
            border-radius: 6px;
        }

        .security-note p {
            font-size: 12px;
            color: #fca5a5;
            margin: 0;
        }

        .footer {
            background: rgba(0, 0, 0, 0.2);
            padding: 20px 24px;
            text-align: center;
            border-top: 1px solid rgba(255, 255, 255, 0.08);
        }

        .footer p {
            font-size: 12px;
            color: #6b7280;
            margin: 0;
        }

        @media (max-width: 480px) {
            .email-header {
                padding: 24px 16px;
            }

            .email-content {
                padding: 24px 16px;
            }

            .email-header h1 {
                font-size: 20px;
            }

            .cta-button {
                padding: 11px 28px;
                font-size: 13px;
            }

            .footer {
                padding: 16px;
            }
        }
    </style>
</head>
<body>
    <div class="email-wrapper">
        <div class="email-container">
            <div class="email-header">
                <div class="logo">Eureka AI</div>
                <h1>Reset Your Password</h1>
                <p>Secure your account with a new password</p>
            </div>

            <div class="email-content">
                <p>Hi <strong>{{ fullName }}</strong>,</p>

                <p>We received a request to reset the password for your Eureka AI account. This link is valid for <span class="highlight">10 minutes</span>.</p>

                <p>Click the button below to create a new password:</p>

                <div class="cta-section">
                    <a href="{{ resetLink }}" class="cta-button">Reset Password</a>
                </div>

                <div class="security-note">
                    <p>We'll never ask for your password via email. If you didn't request this, ignore this message.</p>
                </div>

                <div class="divider"></div>

                <p>Questions? <a href="https://yourdomain.com/support" style="color: #5b7fff; text-decoration: none;">Contact support</a> for help.</p>

                <p style="margin-bottom: 0; margin-top: 20px;">Best regards,<br><strong>The Eureka AI Team</strong></p>
            </div>

            <div class="footer">
                <p>© 2025 Eureka AI. All rights reserved.</p>
            </div>
        </div>
    </div>
</body>
</html>`

const EmailVerificationTemplate = `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Email Verification - Eureka AI</title>
    <link href="https://fonts.googleapis.com/css2?family=Sora:wght@300;400;600&display=swap" rel="stylesheet">
    <style>
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }

        body {
            font-family: "Sora", -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif;
            line-height: 1.6;
            background: #0e0f14;
            padding: 20px;
        }

        .email-wrapper {
            max-width: 520px;
            margin: 0 auto;
        }

        .email-container {
            background: #16171d;
            border-radius: 16px;
            overflow: hidden;
            box-shadow: 0 10px 40px rgba(0, 0, 0, 0.4);
            border: 1px solid rgba(255, 255, 255, 0.08);
        }

        .email-header {
            padding: 32px 24px;
            text-align: center;
        }

        .logo {
            display: inline-block;
            font-size: 24px;
            font-weight: 600;
            color: #5b7fff;
            margin-bottom: 16px;
            letter-spacing: -0.5px;
        }

        .email-header h1 {
            font-size: 24px;
            font-weight: 600;
            color: #e5e7eb;
            margin-bottom: 8px;
            letter-spacing: -0.3px;
        }

        .email-header p {
            font-size: 14px;
            color: #9ca3af;
            font-weight: 300;
        }

        .email-content {
            padding: 32px 24px;
            color: #d1d5db;
        }

        .email-content p {
            margin-bottom: 16px;
            font-size: 14px;
            line-height: 1.7;
        }

        .email-content strong {
            color: #e5e7eb;
            font-weight: 600;
        }

        .highlight {
            color: #5b7fff;
            font-weight: 500;
        }

        .cta-section {
            margin: 28px 0;
            text-align: center;
        }

        .cta-button {
            display: inline-block;
            background: #5b7fff;
            color: white;
            padding: 12px 32px;
            border-radius: 8px;
            text-decoration: none;
            font-weight: 500;
            font-size: 14px;
            letter-spacing: 0.2px;
            transition: all 0.2s ease;
            border: none;
        }

        .cta-button:hover {
            background: #4a6ae8;
            transform: translateY(-1px);
        }

        .divider {
            height: 1px;
            background: rgba(255, 255, 255, 0.08);
            margin: 24px 0;
        }

        .footer {
            background: rgba(0, 0, 0, 0.2);
            padding: 20px 24px;
            text-align: center;
            border-top: 1px solid rgba(255, 255, 255, 0.08);
        }

        .footer p {
            font-size: 12px;
            color: #6b7280;
            margin: 0;
        }

        @media (max-width: 480px) {
            .email-header {
                padding: 24px 16px;
            }

            .email-content {
                padding: 24px 16px;
            }

            .email-header h1 {
                font-size: 20px;
            }

            .cta-button {
                padding: 11px 28px;
                font-size: 13px;
            }

            .footer {
                padding: 16px;
            }
        }
    </style>
</head>
<body>
    <div class="email-wrapper">
        <div class="email-container">
            <div class="email-header">
                <div class="logo">Eureka AI</div>
                <h1>Verify Your Email</h1>
                <p>Confirm your email to activate your account</p>
            </div>

            <div class="email-content">
                <p>Hi <strong>{{ fullName }}</strong>,</p>

                <p>Welcome to Eureka AI! Before you get started, please verify your email address. This link is valid for <span class="highlight">1 hour</span>.</p>

                <p>Click the button below to verify your email:</p>

                <div class="cta-section">
                    <a href="{{ verificationLink }}" class="cta-button">Verify Email</a>
                </div>

                <div class="divider"></div>

                <p style="margin-bottom: 0; margin-top: 20px;">Excited to have you onboard,<br><strong>The Eureka AI Team</strong></p>
            </div>

            <div class="footer">
                <p>© 2025 Eureka AI. All rights reserved.</p>
            </div>
        </div>
    </div>
</body>
</html>`
