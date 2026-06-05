from flask import Flask

def create_app():
    app = Flask(__name__)
    from app.routes import cart_bp
    app.register_blueprint(cart_bp)
    return app
