package repositories

import (
	"context"
	"errors"

	"backend/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrNotFound は、探した行が無かったことを表す。pgx.ErrNoRows を外の層に漏らさないために使う
var ErrNotFound = errors.New("not found")

// ErrDuplicate は、一意制約にぶつかって追加できなかったことを表す。pgconn.PgError を外の層に漏らさないために使う
var ErrDuplicate = errors.New("duplicate")

// uniqueViolation は Postgres の一意制約違反のエラーコード
const uniqueViolation = "23505"

type ProductRepository interface {
	FindByStoreAndBarcode(ctx context.Context, storeID int64, barcode string) (*models.Product, error)
	ListByStore(ctx context.Context, storeID int64) ([]models.Product, error)
	ListByStoreAndIDs(ctx context.Context, storeID int64, ids []int64) ([]models.Product, error)
	Create(ctx context.Context, p *models.Product) (*models.Product, error)
	AddStock(ctx context.Context, storeID int64, barcode string, addQuantity int) (*models.Product, error)
}

type productRepository struct {
	db *pgxpool.Pool
}

func NewProductRepository(db *pgxpool.Pool) ProductRepository {
	return &productRepository{db: db}
}

// FindByStoreAndBarcode は、店舗とバーコードが一致する商品を1件返す。
// スキャンに要る列（id・name・volume_ml・price・quantity）だけを読む。無ければ ErrNotFound
func (r *productRepository) FindByStoreAndBarcode(ctx context.Context, storeID int64, barcode string) (*models.Product, error) {
	p := models.Product{StoreID: storeID, Barcode: barcode}
	err := r.db.QueryRow(ctx,
		`SELECT id, name, volume_ml, price, quantity
		 FROM public.products
		 WHERE store_id = $1 AND barcode = $2`,
		storeID, barcode,
	).Scan(&p.ID, &p.Name, &p.VolumeML, &p.Price, &p.Quantity)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// ListByStore は、店舗の商品を id の順に返す。
// 一覧に要る列（id・barcode・name・volume_ml・price・quantity）だけを読む。1件も無ければ空のスライス
func (r *productRepository) ListByStore(ctx context.Context, storeID int64) ([]models.Product, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, barcode, name, volume_ml, price, quantity
		 FROM public.products
		 WHERE store_id = $1
		 ORDER BY id`,
		storeID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	products := []models.Product{}
	for rows.Next() {
		p := models.Product{StoreID: storeID}
		if err := rows.Scan(&p.ID, &p.Barcode, &p.Name, &p.VolumeML, &p.Price, &p.Quantity); err != nil {
			return nil, err
		}
		products = append(products, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return products, nil
}

// ListByStoreAndIDs は、店舗の商品のうち ids に入っているものを id の順に返す（決済で価格と在庫を読むため）。
// 要る列（id・price・quantity）だけを読む。無い id・ほかの店の id は結果に入らないので、
// 件数が ids より少なければ、どれかが無いということ（判定は services でする）
func (r *productRepository) ListByStoreAndIDs(ctx context.Context, storeID int64, ids []int64) ([]models.Product, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, price, quantity
		 FROM public.products
		 WHERE store_id = $1 AND id = ANY($2)
		 ORDER BY id`,
		storeID, ids,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	products := []models.Product{}
	for rows.Next() {
		p := models.Product{StoreID: storeID}
		if err := rows.Scan(&p.ID, &p.Price, &p.Quantity); err != nil {
			return nil, err
		}
		products = append(products, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return products, nil
}

// Create は、商品を1件追加して、追加した行を返す。
// 同じ店舗に同じバーコードがあれば（unique (store_id, barcode)）ErrDuplicate。
// 先に SELECT で確かめず DB の一意制約に任せるのは、2人が同時に登録してもすり抜けないようにするため
func (r *productRepository) Create(ctx context.Context, p *models.Product) (*models.Product, error) {
	created := models.Product{StoreID: p.StoreID}
	err := r.db.QueryRow(ctx,
		`INSERT INTO public.products (store_id, barcode, name, volume_ml, price, quantity)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 RETURNING id, barcode, name, volume_ml, price, quantity`,
		p.StoreID, p.Barcode, p.Name, p.VolumeML, p.Price, p.Quantity,
	).Scan(&created.ID, &created.Barcode, &created.Name, &created.VolumeML, &created.Price, &created.Quantity)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation {
		return nil, ErrDuplicate
	}
	if err != nil {
		return nil, err
	}
	return &created, nil
}

// AddStock は、店舗とバーコードが一致する商品の在庫を addQuantity だけ増やし、増やしたあとの商品を返す。
// 返すのは要る列（id・name・volume_ml・quantity）だけ。無ければ ErrNotFound。
// 読んでから書き戻さず DB の中で足すのは、同時に在庫を足したり買われたりしても数がずれないようにするため
func (r *productRepository) AddStock(ctx context.Context, storeID int64, barcode string, addQuantity int) (*models.Product, error) {
	p := models.Product{StoreID: storeID, Barcode: barcode}
	err := r.db.QueryRow(ctx,
		`UPDATE public.products
		 SET quantity = quantity + $3
		 WHERE store_id = $1 AND barcode = $2
		 RETURNING id, name, volume_ml, quantity`,
		storeID, barcode, addQuantity,
	).Scan(&p.ID, &p.Name, &p.VolumeML, &p.Quantity)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}
