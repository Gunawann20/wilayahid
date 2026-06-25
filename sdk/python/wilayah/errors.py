class WilayahError(Exception):
    def __init__(self, message: str, code: str = "api_error", status: int = 0) -> None:
        super().__init__(message)
        self.code = code
        self.status = status
